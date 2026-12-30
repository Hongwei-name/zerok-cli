package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	defaultAPIBaseURL              = "https://api.github.com"
	metadataTimeout                = 20 * time.Second
	assetTimeout                   = 2 * time.Minute
	maxMetadataBytes         int64 = 1 << 20
	maxChecksumBytes         int64 = 1 << 20
	maxBinaryBytes           int64 = 100 << 20
	githubAPIVersion               = "2022-11-28"
	checksumAssetName              = "checksums.txt"
	authenticationHintText         = "如果仓库为私有，请设置 GH_TOKEN 或 GITHUB_TOKEN"
	authenticatedMissingHint       = "请确认仓库已发布正式 Release，且令牌具有读取仓库 Contents 的权限"
)

var (
	// ErrNoRelease reports that the repository has no published release visible to the caller.
	ErrNoRelease      = errors.New("仓库尚无可用 Release")
	repositoryPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	sha256Pattern     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	platformPattern   = regexp.MustCompile(`^[a-z0-9]+$`)
)

// ProgressFunc reports download progress in bytes. Total is -1 when unknown.
type ProgressFunc func(downloaded int64, total int64)

// Request controls a single update check and installation attempt.
type Request struct {
	CurrentVersion string
	Repository     string
	APIBaseURL     string
	Token          string
	OnProgress     ProgressFunc
}

// Result describes the release that was found and whether this process installed it.
type Result struct {
	Updated        bool
	CurrentVersion string
	LatestVersion  string
	AssetName      string
	BackupPath     string
}

type releaseResponse struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Run fetches the latest stable release and replaces the running executable when it is newer.
func Run(ctx context.Context, request Request) (result Result, err error) {
	if ctx == nil {
		return Result{}, errors.New("上下文不能为空")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("更新已取消: %w", err)
	}
	if !repositoryPattern.MatchString(request.Repository) {
		return Result{}, fmt.Errorf("Release 仓库标识 %q 不合法", request.Repository)
	}
	apiBaseURL, err := normalizeAPIBaseURL(request.APIBaseURL)
	if err != nil {
		return Result{}, err
	}
	token := strings.TrimSpace(request.Token)
	userAgent := buildUserAgent(request.CurrentVersion)
	client := &http.Client{}
	release, err := fetchLatestRelease(ctx, client, apiBaseURL, request.Repository, token, userAgent)
	if err != nil {
		return Result{}, err
	}
	if !semver.IsValid(release.TagName) {
		return Result{}, fmt.Errorf("最新 Release 标签 %q 不是带 v 前缀的语义化版本", release.TagName)
	}
	result = Result{
		CurrentVersion: request.CurrentVersion,
		LatestVersion:  release.TagName,
	}
	if !needsUpdate(request.CurrentVersion, release.TagName) {
		return result, nil
	}
	assetName, err := binaryAssetName(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return Result{}, err
	}
	result.AssetName = assetName
	binaryAsset, exists := findAsset(release.Assets, assetName)
	if !exists {
		return Result{}, fmt.Errorf("Release %s 缺少当前平台资源 %s", release.TagName, assetName)
	}
	checksumAsset, exists := findAsset(release.Assets, checksumAssetName)
	if !exists {
		return Result{}, fmt.Errorf("Release %s 缺少 %s，拒绝更新", release.TagName, checksumAssetName)
	}
	var checksumContent bytes.Buffer
	if err := downloadAssetTo(
		ctx,
		client,
		apiBaseURL,
		request.Repository,
		token,
		userAgent,
		checksumAsset,
		&checksumContent,
		maxChecksumBytes,
		nil,
	); err != nil {
		return Result{}, err
	}
	expectedChecksum, err := checksumFor(checksumContent.Bytes(), assetName)
	if err != nil {
		return Result{}, err
	}
	targetPath, err := resolveExecutable()
	if err != nil {
		return Result{}, err
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		return Result{}, fmt.Errorf("读取当前可执行文件 %s 失败: %w", targetPath, err)
	}
	if !targetInfo.Mode().IsRegular() {
		return Result{}, fmt.Errorf("当前可执行文件 %s 不是普通文件", targetPath)
	}
	candidatePath, err := downloadCandidate(
		ctx,
		client,
		apiBaseURL,
		request.Repository,
		token,
		userAgent,
		binaryAsset,
		filepath.Dir(targetPath),
		targetInfo.Mode().Perm(),
		expectedChecksum,
		request.OnProgress,
	)
	if err != nil {
		return Result{}, err
	}
	backupPath, err := replaceExecutable(targetPath, candidatePath)
	if err != nil {
		if removeErr := os.Remove(candidatePath); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			return Result{}, errors.Join(err, fmt.Errorf("清理候选更新文件 %s 失败: %w", candidatePath, removeErr))
		}
		return Result{}, err
	}
	result.Updated = true
	result.BackupPath = backupPath
	return result, nil
}

func normalizeAPIBaseURL(rawValue string) (string, error) {
	value := strings.TrimSpace(rawValue)
	if value == "" {
		return defaultAPIBaseURL, nil
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("解析更新 API 地址失败: %w", err)
	}
	if parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("更新 API 地址必须是无用户信息、查询参数和片段的 HTTPS 地址")
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}

func buildUserAgent(currentVersion string) string {
	version := strings.TrimSpace(currentVersion)
	if version == "" {
		version = "dev"
	}
	return "zerok/" + version
}

func fetchLatestRelease(
	ctx context.Context,
	client *http.Client,
	apiBaseURL string,
	repository string,
	token string,
	userAgent string,
) (releaseResponse, error) {
	requestCtx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()
	endpoint := apiBaseURL + "/repos/" + repository + "/releases/latest"
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return releaseResponse{}, fmt.Errorf("创建 Release 查询请求失败: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	request.Header.Set("User-Agent", userAgent)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		return releaseResponse{}, fmt.Errorf("查询最新 Release 失败: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		statusErr := fmt.Errorf("查询最新 Release 失败: GitHub 返回 %s", response.Status)
		if response.StatusCode == http.StatusNotFound {
			if token == "" {
				statusErr = fmt.Errorf("%w: %s；%s", ErrNoRelease, response.Status, authenticationHintText)
			} else {
				statusErr = fmt.Errorf("%w: %s；%s", ErrNoRelease, response.Status, authenticatedMissingHint)
			}
		}
		if response.StatusCode == http.StatusUnauthorized {
			statusErr = fmt.Errorf("查询最新 Release 失败: 更新令牌无效或已过期（%s）", response.Status)
		}
		if closeErr := response.Body.Close(); closeErr != nil {
			return releaseResponse{}, errors.Join(statusErr, fmt.Errorf("关闭 Release 响应失败: %w", closeErr))
		}
		return releaseResponse{}, statusErr
	}
	payload, readErr := io.ReadAll(io.LimitReader(response.Body, maxMetadataBytes+1))
	closeErr := response.Body.Close()
	if readErr != nil {
		readErr = fmt.Errorf("读取 Release 响应失败: %w", readErr)
		if closeErr != nil {
			readErr = errors.Join(readErr, fmt.Errorf("关闭 Release 响应失败: %w", closeErr))
		}
		return releaseResponse{}, readErr
	}
	if closeErr != nil {
		return releaseResponse{}, fmt.Errorf("关闭 Release 响应失败: %w", closeErr)
	}
	if int64(len(payload)) > maxMetadataBytes {
		return releaseResponse{}, errors.New("Release 元数据超过大小上限")
	}
	var release releaseResponse
	if err := json.Unmarshal(payload, &release); err != nil {
		return releaseResponse{}, fmt.Errorf("解析 Release 元数据失败: %w", err)
	}
	if release.TagName == "" {
		return releaseResponse{}, errors.New("最新 Release 缺少标签")
	}
	return release, nil
}

type progressReader struct {
	reader     io.Reader
	total      int64
	downloaded int64
	lastReport time.Time
	onProgress ProgressFunc
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.reader.Read(b)
	if n > 0 {
		p.downloaded += int64(n)
		now := time.Now()
		if p.onProgress != nil && (err == io.EOF || p.downloaded == p.total || now.Sub(p.lastReport) >= 80*time.Millisecond) {
			p.lastReport = now
			p.onProgress(p.downloaded, p.total)
		}
	}
	return n, err
}

func downloadAssetTo(
	ctx context.Context,
	client *http.Client,
	apiBaseURL string,
	repository string,
	token string,
	userAgent string,
	asset releaseAsset,
	destination io.Writer,
	limit int64,
	onProgress ProgressFunc,
) error {
	if asset.ID <= 0 || asset.Size <= 0 || asset.Size > limit {
		return fmt.Errorf("Release 资源 %s 的大小或标识无效", asset.Name)
	}
	requestCtx, cancel := context.WithTimeout(ctx, assetTimeout)
	defer cancel()
	endpoint := fmt.Sprintf("%s/repos/%s/releases/assets/%d", apiBaseURL, repository, asset.ID)
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("创建资源 %s 下载请求失败: %w", asset.Name, err)
	}
	request.Header.Set("Accept", "application/octet-stream")
	request.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	request.Header.Set("User-Agent", userAgent)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("下载 Release 资源 %s 失败: %w", asset.Name, err)
	}
	if response.StatusCode != http.StatusOK {
		statusErr := fmt.Errorf("下载 Release 资源 %s 失败: GitHub 返回 %s", asset.Name, response.Status)
		if closeErr := response.Body.Close(); closeErr != nil {
			return errors.Join(statusErr, fmt.Errorf("关闭资源响应失败: %w", closeErr))
		}
		return statusErr
	}
	var source io.Reader = io.LimitReader(response.Body, limit+1)
	if onProgress != nil {
		source = &progressReader{
			reader:     source,
			total:      asset.Size,
			onProgress: onProgress,
		}
	}
	written, copyErr := io.Copy(destination, source)
	closeErr := response.Body.Close()
	if copyErr != nil {
		copyErr = fmt.Errorf("下载 Release 资源 %s 失败: %w", asset.Name, copyErr)
		if closeErr != nil {
			copyErr = errors.Join(copyErr, fmt.Errorf("关闭资源响应失败: %w", closeErr))
		}
		return copyErr
	}
	if closeErr != nil {
		return fmt.Errorf("关闭资源响应失败: %w", closeErr)
	}
	if written > limit {
		return fmt.Errorf("Release 资源 %s 超过大小上限 %d 字节", asset.Name, limit)
	}
	if written != asset.Size {
		return fmt.Errorf("Release 资源 %s 大小不符: 期望 %d 字节，实际 %d 字节", asset.Name, asset.Size, written)
	}
	return nil
}

func downloadCandidate(
	ctx context.Context,
	client *http.Client,
	apiBaseURL string,
	repository string,
	token string,
	userAgent string,
	asset releaseAsset,
	directory string,
	mode fs.FileMode,
	expectedChecksum string,
	onProgress ProgressFunc,
) (candidatePath string, err error) {
	candidate, err := os.CreateTemp(directory, ".zerok-update-*")
	if err != nil {
		return "", fmt.Errorf("在 %s 创建更新临时文件失败: %w", directory, err)
	}
	candidatePath = candidate.Name()
	completed := false
	defer func() {
		if completed {
			return
		}
		if removeErr := os.Remove(candidatePath); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("清理候选更新文件 %s 失败: %w", candidatePath, removeErr))
		}
	}()
	hasher := sha256.New()
	downloadErr := downloadAssetTo(
		ctx,
		client,
		apiBaseURL,
		repository,
		token,
		userAgent,
		asset,
		io.MultiWriter(candidate, hasher),
		maxBinaryBytes,
		onProgress,
	)
	if downloadErr != nil {
		if closeErr := candidate.Close(); closeErr != nil {
			return "", errors.Join(downloadErr, fmt.Errorf("关闭候选更新文件失败: %w", closeErr))
		}
		return "", downloadErr
	}
	if syncErr := candidate.Sync(); syncErr != nil {
		closeErr := candidate.Close()
		if closeErr != nil {
			return "", errors.Join(
				fmt.Errorf("刷新候选更新文件失败: %w", syncErr),
				fmt.Errorf("关闭候选更新文件失败: %w", closeErr),
			)
		}
		return "", fmt.Errorf("刷新候选更新文件失败: %w", syncErr)
	}
	if closeErr := candidate.Close(); closeErr != nil {
		return "", fmt.Errorf("关闭候选更新文件失败: %w", closeErr)
	}
	if chmodErr := os.Chmod(candidatePath, mode); chmodErr != nil {
		return "", fmt.Errorf("设置候选更新文件权限失败: %w", chmodErr)
	}
	actualChecksum := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actualChecksum, expectedChecksum) {
		return "", fmt.Errorf("更新包 SHA-256 校验失败: 期望 %s，实际 %s", expectedChecksum, actualChecksum)
	}
	completed = true
	return candidatePath, nil
}

func checksumFor(content []byte, assetName string) (string, error) {
	foundChecksum := ""
	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.Fields(strings.TrimSuffix(line, "\r"))
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return "", fmt.Errorf("checksums.txt 存在无效行: %q", line)
		}
		digest := strings.ToLower(fields[0])
		if !sha256Pattern.MatchString(digest) {
			return "", fmt.Errorf("checksums.txt 存在无效 SHA-256: %q", fields[0])
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name != assetName {
			continue
		}
		if foundChecksum != "" && foundChecksum != digest {
			return "", fmt.Errorf("checksums.txt 中 %s 存在冲突校验值", assetName)
		}
		foundChecksum = digest
	}
	if foundChecksum == "" {
		return "", fmt.Errorf("checksums.txt 中缺少 %s 的校验值", assetName)
	}
	return foundChecksum, nil
}

func needsUpdate(currentVersion string, latestVersion string) bool {
	if !semver.IsValid(latestVersion) {
		return false
	}
	normalizedCurrent := strings.TrimSpace(currentVersion)
	if normalizedCurrent != "" && !strings.HasPrefix(normalizedCurrent, "v") {
		normalizedCurrent = "v" + normalizedCurrent
	}
	if !semver.IsValid(normalizedCurrent) {
		return true
	}
	return semver.Compare(normalizedCurrent, latestVersion) < 0
}

func binaryAssetName(goos string, goarch string) (string, error) {
	if !platformPattern.MatchString(goos) || !platformPattern.MatchString(goarch) {
		return "", fmt.Errorf("当前平台标识 %s/%s 不合法", goos, goarch)
	}
	extension := ""
	if goos == "windows" {
		extension = ".exe"
	}
	return "zerok_" + goos + "_" + goarch + extension, nil
}

func findAsset(assets []releaseAsset, name string) (releaseAsset, bool) {
	for _, asset := range assets {
		if asset.Name == name {
			return asset, true
		}
	}
	return releaseAsset{}, false
}

func resolveExecutable() (string, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("定位当前可执行文件失败: %w", err)
	}
	resolvedPath, err := filepath.EvalSymlinks(executablePath)
	if err != nil {
		return "", fmt.Errorf("解析当前可执行文件路径 %s 失败: %w", executablePath, err)
	}
	absolutePath, err := filepath.Abs(resolvedPath)
	if err != nil {
		return "", fmt.Errorf("解析当前可执行文件绝对路径失败: %w", err)
	}
	return absolutePath, nil
}

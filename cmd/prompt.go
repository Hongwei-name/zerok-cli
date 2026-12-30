package cmd

import (
	"fmt"
	"os"

	"github.com/Hongwei-name/zerok-cli/internal/envdetect"
	"github.com/charmbracelet/huh"
	"github.com/mattn/go-isatty"
)

func isInteractiveTerminal() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) && isatty.IsTerminal(os.Stdout.Fd())
}

func promptJavaVersion(detected string) (string, error) {
	options := []huh.Option[string]{
		buildJavaOption("17", detected),
		buildJavaOption("21", detected),
		buildJavaOption("25", detected),
	}
	selected := "17"
	if detected == "17" || detected == "21" || detected == "25" {
		selected = detected
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("选择 Java 目标版本").
				Options(options...).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return "", err
	}
	return selected, nil
}

func buildJavaOption(version string, detected string) huh.Option[string] {
	label := version
	if version == detected {
		label = fmt.Sprintf("%s (本机已检测到)", version)
	}
	return huh.NewOption(label, version)
}

func promptFrontendFramework(env envdetect.EnvInfo) (string, error) {
	viteHint := envdetect.RecommendViteVersion(env.NodeVersion)
	desc := fmt.Sprintf("推荐 Vite %s", viteHint)
	if env.NodeVersion != "" {
		desc = fmt.Sprintf("检测到 Node %s，将适配 Vite %s", env.NodeVersion, viteHint)
	}
	selected := "vue-ts"
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("选择前端框架").
				Description(desc).
				Options(
					huh.NewOption("Vue 3 + TypeScript + Vite", "vue-ts"),
					huh.NewOption("Vue 3 + JavaScript + Vite", "vue"),
					huh.NewOption("React + TypeScript + Vite", "react-ts"),
					huh.NewOption("uni-app (Vue 3)", "uniapp"),
				).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return "", err
	}
	return selected, nil
}

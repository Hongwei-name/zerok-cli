package cmd

import (
	"fmt"
	"os"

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

func promptFrontendFramework() (string, error) {
	selected := "vue"
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("选择前端框架").
				Options(
					huh.NewOption("Vue 3 + JavaScript + Vite", "vue"),
					huh.NewOption("React + JSX + Vite", "react"),
					huh.NewOption("uni-app (Vue 3)", "uniapp"),
					huh.NewOption("静态 Node 前端", "static"),
				).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return "", err
	}
	return selected, nil
}

package app

import (
	"fmt"
	"io"
	"os"
)

// DefaultBanner содержит стандартный ASCII-логотип фреймворка forge-go.
const DefaultBanner = `
███████╗ ██████╗ ██████╗  ██████╗ ███████╗      ██████╗  ██████╗ 
██╔════╝██╔═══██╗██╔══██╗██╔════╝ ██╔════╝     ██╔════╝ ██╔═══██╗
█████╗  ██║   ██║██████╔╝██║  ███╗█████╗ █████╗██║  ███╗██║   ██║
██╔══╝  ██║   ██║██╔══██╗██║   ██║██╔══╝ ╚════╝██║   ██║██║   ██║
██║     ╚██████╔╝██║  ██║╚██████╔╝███████╗     ╚██████╔╝╚██████╔╝
╚═╝      ╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚══════╝      ╚═════╝  ╚═════╝ 
`

// BannerPrinter определяет сигнатуру функции вывода стартового баннера приложения.
type BannerPrinter func(w io.Writer, appName, version string)

// PrintDefaultBanner выводит стандартный ASCII-баннер фреймворка forge-go,
// дополняя его названием приложения и версией (по аналогии с Quarkus).
func PrintDefaultBanner(w io.Writer, appName, version string) {
	if w == nil {
		w = os.Stdout
	}
	_, _ = fmt.Fprintf(w, "%s :: %s :: (%s)\n\n", DefaultBanner, appName, version)
}

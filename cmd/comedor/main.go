package main

import (
	"flag"
	"fmt"
	"os"

	"edu.unap.comedor/internal/bootstrap"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error al iniciar Comedor Offline:", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.json", "ruta al archivo de configuración JSON")
	flag.Parse()

	application, closeResources, err := bootstrap.Build(*configPath)
	if err != nil {
		return err
	}
	defer closeResources()
	if err := application.Run(); err != nil {
		application.Ctx.Logger.Error("application stopped with an error", "error", err)
		return err
	}
	return nil
}

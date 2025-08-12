package main

import (
	"log/slog"
	"os/exec"
)

func main() {
	cmd := exec.Command(
		"goose",
		"-env", "../.env", // Aponta para o .env na raiz do projeto
		"up",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		slog.Error("Migration failed", "err", err, "output", string(output))
		panic(err)
	}
	slog.Info("Migration executed successfully", "output", string(output))
}

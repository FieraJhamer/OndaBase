package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

var publishPaths = []string{
	"web/src/data/productos.json",
	"web/src/data/drops.json",
	"web/src/data/config.json",
	"web/src/pages/index.astro",
	"web/public/uploads",
}

const publishCommitMsg = "content: actualizar catalogo desde admin"

// publishChanges stages only the files managed by the app, commits them when
// needed, pushes the current branch and triggers the deploy workflow with a tag.
func publishChanges(root string) error {
	if out, _, err := runGit(root, "rev-parse", "--is-inside-work-tree"); err != nil {
		return fmt.Errorf("la carpeta del proyecto no es un repositorio Git: %s", gitErrorText(out, err))
	}

	addArgs := append([]string{"add", "-A", "--"}, publishPaths...)
	if out, _, err := runGit(root, addArgs...); err != nil {
		return fmt.Errorf("no se pudieron preparar los cambios: %s", gitErrorText(out, err))
	}

	diffArgs := append([]string{"diff", "--cached", "--quiet", "--"}, publishPaths...)
	_, code, err := runGit(root, diffArgs...)
	if err != nil && code != 1 {
		return fmt.Errorf("no se pudieron revisar los cambios: %w", err)
	}
	changed := code == 1

	if changed {
		commitArgs := append([]string{"commit", "--only", "-m", publishCommitMsg, "--"}, publishPaths...)
		if out, _, err := runGit(root, commitArgs...); err != nil {
			return fmt.Errorf("no se pudo crear el commit: %s", gitErrorText(out, err))
		}
	}

	if out, _, err := runGit(root, "push"); err != nil {
		return fmt.Errorf("no se pudo hacer push: %s", gitErrorText(out, err))
	}
	tag := fmt.Sprintf("deploy-%d", time.Now().UnixNano())
	if out, _, err := runGit(root, "tag", tag); err != nil {
		return fmt.Errorf("no se pudo crear el tag de deploy: %s", gitErrorText(out, err))
	}
	if out, _, err := runGit(root, "push", "origin", "refs/tags/"+tag); err != nil {
		return fmt.Errorf("no se pudo disparar el deploy: %s", gitErrorText(out, err))
	}
	return nil
}

func runGit(root string, args ...string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0, nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return string(out), -1, errors.New("Git tardó demasiado y se canceló")
	}
	if errors.Is(err, exec.ErrNotFound) {
		return string(out), -1, errors.New("Git no está instalado o no está en el PATH")
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode(), err
	}
	return string(out), -1, err
}

func gitErrorText(out string, err error) string {
	if msg := strings.TrimSpace(out); msg != "" {
		return msg
	}
	if err != nil {
		return err.Error()
	}
	return "error desconocido"
}

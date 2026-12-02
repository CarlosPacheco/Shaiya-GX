package control

import (
	"github.com/Spelunkern/Shaiya-GX/server/internal/config"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"os"
	"path/filepath"
	"strings"
)

func EnsureDatabase() error {
	if err := config.LoadRuntimeEnvFrom(RepoRoot()); err != nil {
		return err
	}
	return db.Open(db.UserData, db.GameData, db.GameDefs)
}

// No external database process needs to be stopped.
func StopDatabase() {}

// lastLogLine returns the last non-empty line of logs/<name>.log.
func lastLogLine(name string) string {
	data, err := os.ReadFile(filepath.Join(RepoRoot(), "logs", name+".log"))
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

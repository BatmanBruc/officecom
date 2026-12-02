package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// applySQLMigrations применяет версионированные SQL-миграции ровно один раз.
func applySQLMigrations(ctx context.Context, db *gorm.DB) error {
	if err := db.WithContext(ctx).Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`).Error; err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		version := strings.TrimSuffix(entry.Name(), ".sql")

		var applied int64
		if err := db.WithContext(ctx).
			Raw("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).
			Scan(&applied).Error; err != nil {
			return fmt.Errorf("check migration %s: %w", version, err)
		}
		if applied > 0 {
			continue
		}

		content, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", version, err)
		}

		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for _, statement := range splitSQLStatements(string(content)) {
				if err := tx.Exec(statement).Error; err != nil {
					return fmt.Errorf("migration %s: %w", version, err)
				}
			}
			if err := tx.Exec(
				"INSERT INTO schema_migrations (version) VALUES (?)",
				version,
			).Error; err != nil {
				return fmt.Errorf("record migration %s: %w", version, err)
			}
			return nil
		}); err != nil {
			return err
		}
	}

	return nil
}

// splitSQLStatements делит SQL на команды, не разбивая строки и dollar-quoted блоки.
func splitSQLStatements(sql string) []string {
	var statements []string
	var current strings.Builder
	inSingle := false
	inDouble := false
	inLineComment := false
	inBlockComment := false
	dollarTag := ""

	runes := []rune(sql)
	for index := 0; index < len(runes); index++ {
		char := runes[index]
		next := rune(0)
		if index+1 < len(runes) {
			next = runes[index+1]
		}

		if inLineComment {
			if char == '\n' {
				inLineComment = false
				current.WriteRune(char)
			}
			continue
		}
		if inBlockComment {
			if char == '*' && next == '/' {
				inBlockComment = false
				index++
			}
			continue
		}
		if dollarTag != "" {
			current.WriteRune(char)
			if char == '$' && strings.HasPrefix(string(runes[index:]), dollarTag) {
				tagLength := len([]rune(dollarTag))
				for offset := 1; offset < tagLength; offset++ {
					current.WriteRune(runes[index+offset])
				}
				index += tagLength - 1
				dollarTag = ""
			}
			continue
		}

		if inSingle {
			current.WriteRune(char)
			if char == '\'' {
				if next == '\'' {
					current.WriteRune(next)
					index++
				} else {
					inSingle = false
				}
			}
			continue
		}
		if inDouble {
			current.WriteRune(char)
			if char == '"' {
				inDouble = false
			}
			continue
		}

		switch {
		case char == '-' && next == '-':
			inLineComment = true
			index++
		case char == '/' && next == '*':
			inBlockComment = true
			index++
		case char == '\'':
			inSingle = true
			current.WriteRune(char)
		case char == '"':
			inDouble = true
			current.WriteRune(char)
		case char == '$':
			tag := readDollarTag(runes[index:])
			if tag != "" {
				dollarTag = tag
				current.WriteString(tag)
				index += len([]rune(tag)) - 1
			} else {
				current.WriteRune(char)
			}
		case char == ';':
			if strings.TrimSpace(current.String()) != "" {
				statements = append(statements, strings.TrimSpace(current.String()))
			}
			current.Reset()
		default:
			current.WriteRune(char)
		}
	}

	if strings.TrimSpace(current.String()) != "" {
		statements = append(statements, strings.TrimSpace(current.String()))
	}
	return statements
}

func readDollarTag(runes []rune) string {
	if len(runes) < 2 || runes[0] != '$' {
		return ""
	}
	for index := 1; index < len(runes); index++ {
		char := runes[index]
		if char == '$' {
			return string(runes[:index+1])
		}
		if !(char == '_' || char >= 'a' && char <= 'z' ||
			char >= 'A' && char <= 'Z' || char >= '0' && char <= '9') {
			return ""
		}
	}
	return ""
}

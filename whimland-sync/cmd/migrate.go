package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/ethereum/go-ethereum/log"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"gorm.io/gorm"

	// 你的内部包

	"github.com/ProjectsTask/WhimLandBase/logger/xzap"
	"github.com/ProjectsTask/WhimLandSync/model"
	"github.com/ProjectsTask/WhimLandSync/service/config"
)

func NewMigrateCmd() *cobra.Command {
	var (
		migrationsDir string
	)

	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run SQL migrations in the given folder (exec *.sql files)",
		RunE: func(c *cobra.Command, args []string) error {
			// 优雅中断：Ctrl+C / SIGTERM
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			log.Root().SetHandler(log.StreamHandler(os.Stdout, log.TerminalFormat(true)))
			log.Info("Running migrations...")

			cfg, err := config.UnmarshalCmdConfig() // 读取和解析配置文件
			if err != nil {
				xzap.WithContext(ctx).Error("Failed to unmarshal config", zap.Error(err))
				return nil
			}

			_, err = xzap.SetUp(*cfg.Log) // 初始化日志模块
			if err != nil {
				xzap.WithContext(ctx).Error("Failed to set up logger", zap.Error(err))
				return err
			}

			db := model.NewDB(cfg.DB)

			defer func() {
				sql, err := db.DB()
				if err != nil {
					return
				}
				sql.Close()
			}()

			// 执行迁移
			dbConn := &DB{db}
			if err := dbConn.ExecuteSQLMigration(migrationsDir); err != nil {
				log.Error("migration failed", "err", err)
				return err
			}
			log.Info("migration finished")
			return nil
		},
	}

	cmd.Flags().StringVar(&migrationsDir, "migrations", "./db/migrations", "folder containing .sql files (will be executed)")

	return cmd
}

func init() {
	// 将api初始化命令添加到主命令中
	rootCmd.AddCommand(NewMigrateCmd())
}

type DB struct {
	*gorm.DB
}

func (db *DB) ExecuteSQLMigration(migrationsFolder string) error {
	err := filepath.Walk(migrationsFolder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return errors.Wrap(err, fmt.Sprintf("Failed to process migration file: %s", path))
		}
		if info.IsDir() {
			if path != migrationsFolder {
				return filepath.SkipDir
			}
			return nil
		}

		if filepath.Ext(path) != ".sql" {
			return nil
		}

		fileContent, readErr := os.ReadFile(path)
		if readErr != nil {
			return errors.Wrap(readErr, fmt.Sprintf("Error reading SQL file: %s", path))
		}

		execErr := db.Exec(string(fileContent)).Error
		if execErr != nil {
			return errors.Wrap(execErr, fmt.Sprintf("Error executing SQL script: %s", path))
		}
		return nil
	})
	return err
}

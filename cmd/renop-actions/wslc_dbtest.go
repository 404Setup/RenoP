/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"renop/pkg/hex"
	"slices"
	"strings"
	"syscall"
	"time"
)

func runTestDatabasesWSLC(args []string) (returnErr error) {
	fs := flag.NewFlagSet("test-databases-wslc", flag.ContinueOnError)
	driversFlag := fs.String("drivers", "mysql,postgres,clickhouse", "Comma-separated drivers (mysql,postgres,clickhouse)")
	DriversFlag := fs.String("Drivers", "", "Alias for drivers")
	mysqlImageFlag := fs.String("mysql-image", "public.ecr.aws/docker/library/mysql:8.4", "MySQL container image")
	MySQLImageFlag := fs.String("MySQLImage", "", "Alias for mysql-image")
	postgresImageFlag := fs.String("postgres-image", "public.ecr.aws/docker/library/postgres:17", "PostgreSQL container image")
	PostgresImageFlag := fs.String("PostgresImage", "", "Alias for postgres-image")
	clickhouseImageFlag := fs.String("clickhouse-image", "clickhouse/clickhouse-server:25.8", "ClickHouse container image")
	ClickHouseImageFlag := fs.String("ClickHouseImage", "", "Alias for clickhouse-image")
	mysqlPortFlag := fs.Int("mysql-port", 13306, "Loopback port for MySQL")
	MySQLPortFlag := fs.Int("MySQLPort", 0, "Alias for mysql-port")
	postgresPortFlag := fs.Int("postgres-port", 15432, "Loopback port for PostgreSQL")
	PostgresPortFlag := fs.Int("PostgresPort", 0, "Alias for postgres-port")
	clickhousePortFlag := fs.Int("clickhouse-port", 19000, "Loopback port for ClickHouse")
	ClickHousePortFlag := fs.Int("ClickHousePort", 0, "Alias for clickhouse-port")
	readyTimeoutFlag := fs.Int("ready-timeout", 180, "Readiness timeout in seconds")
	ReadyTimeoutFlag := fs.Int("ReadyTimeoutSeconds", 0, "Alias for ready-timeout")
	rootFlag := fs.String("root", ".", "Repository root directory")

	if err := fs.Parse(args); err != nil {
		return err
	}

	rawDrivers := firstNonEmpty(*DriversFlag, *driversFlag)
	mysqlImage := firstNonEmpty(*MySQLImageFlag, *mysqlImageFlag)
	postgresImage := firstNonEmpty(*PostgresImageFlag, *postgresImageFlag)
	clickhouseImage := firstNonEmpty(*ClickHouseImageFlag, *clickhouseImageFlag)

	mysqlPort := *mysqlPortFlag
	if *MySQLPortFlag != 0 {
		mysqlPort = *MySQLPortFlag
	}
	postgresPort := *postgresPortFlag
	if *PostgresPortFlag != 0 {
		postgresPort = *PostgresPortFlag
	}
	clickhousePort := *clickhousePortFlag
	if *ClickHousePortFlag != 0 {
		clickhousePort = *ClickHousePortFlag
	}
	readyTimeout := *readyTimeoutFlag
	if *ReadyTimeoutFlag != 0 {
		readyTimeout = *ReadyTimeoutFlag
	}

	if mysqlPort < 1024 || mysqlPort > 65535 || postgresPort < 1024 || postgresPort > 65535 || clickhousePort < 1024 || clickhousePort > 65535 {
		return errors.New("database ports must be between 1024 and 65535")
	}
	if readyTimeout < 30 || readyTimeout > 600 {
		return errors.New("ready timeout must be between 30 and 600 seconds")
	}

	var drivers []string
	for token := range strings.SplitSeq(rawDrivers, ",") {
		driver := strings.ToLower(strings.TrimSpace(token))
		if driver == "" {
			continue
		}
		if driver != "mysql" && driver != "postgres" && driver != "clickhouse" {
			return fmt.Errorf("unsupported database driver: %s", driver)
		}
		if !slices.Contains(drivers, driver) {
			drivers = append(drivers, driver)
		}
	}
	if len(drivers) == 0 {
		return errors.New("at least one database driver must be selected")
	}

	wslcBin, err := exec.LookPath("wslc")
	if err != nil {
		return fmt.Errorf("wslc container CLI not found on PATH: %w", err)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("go toolchain not found on PATH: %w", err)
	}
	repoRoot, err := filepath.Abs(*rootFlag)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var pwBytes [24]byte
	if _, err := rand.Read(pwBytes[:]); err != nil {
		return err
	}
	password := hex.EncodeToString(pwBytes[:])

	var idBytes [6]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return err
	}
	prefix := "renop-dbtest-" + hex.EncodeToString(idBytes[:])

	var startedContainers []string
	defer func() {
		for _, name := range startedContainers {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			stopCmd := exec.CommandContext(ctx, wslcBin, "stop", "--time", "20", name)
			if err := stopCmd.Run(); err != nil {
				returnErr = errors.Join(returnErr, fmt.Errorf("could not stop task-owned container %s: %w", name, err))
			}
			cancel()
		}
	}()

	var mysqlDSN, postgresDSN, clickhouseDSN string

	for _, driver := range drivers {
		name := prefix + "-" + driver
		runArgs := []string{"run", "--detach", "--rm", "--name", name}
		var probe []string
		switch driver {
		case "mysql":
			runArgs = append(runArgs,
				"--memory", "1g",
				"--publish", fmt.Sprintf("127.0.0.1:%d:3306", mysqlPort),
				"--env", "MYSQL_ROOT_PASSWORD="+password,
				"--env", "MYSQL_ROOT_HOST=%",
				mysqlImage,
			)
			probe = []string{"mysqladmin", "--user=root", "--password=" + password, "ping", "--silent"}
			mysqlDSN = fmt.Sprintf("root:%s@tcp(127.0.0.1:%d)/?parseTime=true", password, mysqlPort)
		case "postgres":
			runArgs = append(runArgs,
				"--memory", "768m",
				"--publish", fmt.Sprintf("127.0.0.1:%d:5432", postgresPort),
				"--env", "POSTGRES_PASSWORD="+password,
				postgresImage,
			)
			probe = []string{"pg_isready", "--user=postgres"}
			postgresDSN = fmt.Sprintf("postgres://postgres:%s@127.0.0.1:%d/postgres?sslmode=disable", password, postgresPort)
		case "clickhouse":
			runArgs = append(runArgs,
				"--memory", "2g",
				"--ulimit", "nofile=262144:262144",
				"--publish", fmt.Sprintf("127.0.0.1:%d:9000", clickhousePort),
				"--env", "CLICKHOUSE_USER=renop_test",
				"--env", "CLICKHOUSE_PASSWORD="+password,
				"--env", "CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT=1",
				clickhouseImage,
			)
			probe = []string{"clickhouse-client", "--user", "renop_test", "--password", password, "--query", "SELECT 1"}
			clickhouseDSN = fmt.Sprintf("clickhouse://renop_test:%s@127.0.0.1:%d/default", password, clickhousePort)
		}

		startCmd := exec.CommandContext(ctx, wslcBin, runArgs...)
		startCmd.Stdout = os.Stdout
		startCmd.Stderr = os.Stderr
		startedContainers = append(startedContainers, name)
		if err := startCmd.Run(); err != nil {
			return fmt.Errorf("WSLC run failed for %s: %w", driver, err)
		}

		if err := waitWSLCDatabase(ctx, wslcBin, name, probe, time.Duration(readyTimeout)*time.Second); err != nil {
			return err
		}
		fmt.Printf("Ready: isolated %s database.\n", driver)
	}

	tests := []string{"TestSQLiteDriverContract"}
	for _, driver := range drivers {
		switch driver {
		case "mysql":
			tests = append(tests, "TestMySQL")
		case "postgres":
			tests = append(tests, "TestPostgres")
		case "clickhouse":
			tests = append(tests, "TestClickHouseNative")
		}
	}

	testPattern := "^(" + strings.Join(tests, "|") + ")"
	testCmd := exec.CommandContext(ctx, goBin, "test", "-count=1", "-p", "1", "-timeout", "10m", "-v", "./internal/database", "-run", testPattern)
	testCmd.Dir = repoRoot
	testCmd.Stdout = os.Stdout
	testCmd.Stderr = os.Stderr

	env := make([]string, 0, len(os.Environ())+4)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "GOENV=") ||
			strings.HasPrefix(entry, "RENOP_TEST_MYSQL_DSN=") ||
			strings.HasPrefix(entry, "RENOP_TEST_POSTGRES_DSN=") ||
			strings.HasPrefix(entry, "RENOP_TEST_CLICKHOUSE_DSN=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "GOENV=off")
	if mysqlDSN != "" {
		env = append(env, "RENOP_TEST_MYSQL_DSN="+mysqlDSN)
	}
	if postgresDSN != "" {
		env = append(env, "RENOP_TEST_POSTGRES_DSN="+postgresDSN)
	}
	if clickhouseDSN != "" {
		env = append(env, "RENOP_TEST_CLICKHOUSE_DSN="+clickhouseDSN)
	}
	testCmd.Env = env

	if err := testCmd.Run(); err != nil {
		return fmt.Errorf("database integration tests failed: %w", err)
	}
	return nil
}

func waitWSLCDatabase(parent context.Context, wslcBin, containerName string, probe []string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	execArgs := append([]string{"exec", containerName}, probe...)
	for {
		cmd := exec.CommandContext(ctx, wslcBin, execArgs...)
		if err := cmd.Run(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("isolated database %s did not become ready within %s: %w", containerName, timeout, ctx.Err())
		case <-time.After(2 * time.Second):
		}
	}
}

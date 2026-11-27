package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"

	"github.com/gentcod/db-admin/cmd/start"
	cmd "github.com/gentcod/db-admin/internal/cli/root"
	"github.com/gentcod/db-admin/internal/config"
	"github.com/gentcod/db-admin/internal/pkg/utils"
)

func main() {
	dbDriver, dbConnString := start.Execute()
	conn, err := sql.Open(dbDriver, dbConnString)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize db: %v\n", err)
		return
	}

	defer conn.Close()
	if err := conn.Ping(); err != nil {
		fmt.Fprintf(os.Stderr, "unable to connect to db: %v\n", err)
		return
	}

	config.Cfg = config.NewConfig(conn, dbDriver)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("\nInteractive DbAdmin CLI (type 'exit' to quit)")
	for {
		fmt.Print("\ndbadmin> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nExiting DbAdmin CLI.")
				return
			}
			fmt.Fprintln(os.Stderr, "error reading input:", err)
			continue
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			return
		}

		args, err := utils.SplitArgs(input)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error parsing command:", err)
			continue
		}

		os.Args = append([]string{os.Args[0]}, args...)
		cmd.Execute()
	}
}

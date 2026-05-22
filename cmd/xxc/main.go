package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser"
	"github.com/eosproject/xxc/hyper/tokenizer"
	"github.com/eosproject/xxc/internal/helpers"
	"github.com/urfave/cli/v3"
)

func main() {
	root := cli.Command{
		Name:  "xxc",
		Usage: "Hyper programming language compiler&interpreter Go implementation",
		Commands: []*cli.Command{
			{
				Name:  "pipeline",
				Usage: "Trace through compiler pipeline",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "out-stage", Value: "parsed"},
					&cli.StringFlag{Name: "in-stage", Value: "file"},
					&cli.StringFlag{Name: "in", Aliases: []string{"i"}, Required: true},
				},
				Action: func(ctx context.Context, c *cli.Command) (err error) {
					source := c.String("in")
					file, err := os.Open(source)
					if err != nil {
						return fmt.Errorf("open file %s: %w", source, err)
					}
					defer helpers.DeferError(file.Close, &err)

					outStage := c.String("out-stage")
					printer := json.NewEncoder(os.Stdout)
					printer.SetIndent("", "  ")

					var tokens []hyper.Token
					var ast []hyper.Statement

					switch c.String("in-stage") {
					case "file":
						if outStage == "file" {
							if _, err = io.Copy(os.Stdout, file); err != nil {
								return fmt.Errorf("read file %s: %w", source, err)
							}
							break
						}

						tokenizer := tokenizer.NewTokenizer()
						if _, err = io.Copy(tokenizer, file); err != nil {
							return fmt.Errorf("read and tokenize: %w", err)
						}
						if errs := tokenizer.GetErrors(); len(errs) > 0 {
							for _, v := range errs {
								fmt.Print(hyper.PrettyPrint(v, source))
							}

							return nil
						}

						tokens = tokenizer.Load()

						fallthrough
					case "tokenized":
						if outStage == "tokenized" {
							if err = printer.Encode(tokens); err != nil {
								return fmt.Errorf("json encode and write tokens dump: %w", err)
							}
							break
						}

						if tokens == nil {
							if err = json.NewDecoder(file).Decode(&tokens); err != nil {
								return fmt.Errorf("json read and decode tokens: %w", err)
							}
						}

						tokens = append(tokens, hyper.EOFToken)

						parser := parser.New()
						err := parser.Feed(tokens)

						if err != nil {
							log.Fatal(err)
						}

						ast = parser.Statements()

						fallthrough
					case "parsed":
						if outStage == "parsed" {
							if err = printer.Encode(ast); err != nil {
								return fmt.Errorf("json encode and write tokens dump: %w", err)
							}
							break
						}
					}

					return nil
				},
			},
		},
	}

	// ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	// defer cancel()

	if err := root.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

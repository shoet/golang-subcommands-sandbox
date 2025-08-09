package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/google/subcommands"
)

/*
Commandインターフェースに準拠した構造体を実装する
*/

// `print`というサブコマンドを定義する一群 ///// ここから
type printCmd struct {
	capitalize bool
	lower      bool
}

// `print`サブコマンドを定義
func (*printCmd) Name() string     { return "print" }                 // コマンド名
func (*printCmd) Synopsis() string { return "Print args to stdout." } // 説明
func (*printCmd) Usage() string { // 使い方
	return `print [OPTIONS] <args>:

Print args to stdout.

OPTIONS:
`
}

// `print`サブコマンドのオプションを定義
// 第1引数: オプションの格納先の変数
// 第2引数: オプション名
// 第3引数: デフォルト値
// 第4引数: 説明
func (p *printCmd) SetFlags(f *flag.FlagSet) { // フラグの定義
	f.BoolVar(&p.capitalize, "capitalize", false, "capitalize output. '--capitalize <args>'") // `capitalize`というオプションを定義する
	f.BoolVar(&p.lower, "lower", false, "lower output")                                       // `lower`というオプションを定義する
}

func (p *printCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	for _, arg := range f.Args() {
		if p.capitalize {
			arg = strings.ToUpper(arg)
		}
		if p.lower {
			arg = strings.ToLower(arg)
		}
		fmt.Printf("%s ", arg)
	}
	fmt.Println()
	return subcommands.ExitSuccess
}

//////////////////////////////////////////////// ここまで

func main() {
	// subcommandsパッケージに用意されているHelpを表示するコマンドを登録する
	subcommands.Register(subcommands.HelpCommand(), "")

	// subcommandsパッケージに用意されているFlagsを表示するコマンドを登録する
	// サブコマンドに設定されているフラグの説明を表示する
	subcommands.Register(subcommands.FlagsCommand(), "")

	// subcommandsパッケージに用意されているCommandsを表示するコマンドを登録する
	// サブコマンドの一覧を表示する
	subcommands.Register(subcommands.CommandsCommand(), "")

	// `print`というサブコマンドを登録する
	// 以下のようにグループに分けられるようになる
	/*
		Usage: main <flags> <subcommand> <subcommand args>

		Subcommands:
				commands         list all command names
				flags            describe all known top-level flags
				help             describe subcommands and their syntax

		Subcommands for print:
				print            Print args to stdout.
	*/
	subcommands.Register(&printCmd{}, "print")

	flag.Parse()
	ctx := context.Background()
	os.Exit(int(subcommands.Execute(ctx)))
}

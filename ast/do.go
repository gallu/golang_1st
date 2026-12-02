package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	_, selfFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Println("Failed to get caller information")
		return
	}

	baseDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	dir := baseDir // 対象ディレクトリ

	count := 0

	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// 自分自身は対象にしない
		if selfFile == path {
			return nil
		}
		// .go ファイルのみを対象にする
		if !d.IsDir() && filepath.Ext(path) == ".go" {
			// fmt.Println(path, filepath.Base(path), filepath.Ext(path))
			count += analysysAst(path)
		}
		return nil
	})

	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("count", count)
}

func analysysAst(path string) int {
	count := 0
	funcArray := map[string]struct{}{}
	classArray := []string{}

	fs := token.NewFileSet()
	node, err := parser.ParseFile(fs, path, nil, parser.AllErrors)
	if err != nil {
		fmt.Printf("Failed to parse file %s: %v\n", path, err)
		return count
	}
	// ast.Print(fs, node)

	fmt.Println(path)
	ast.Inspect(node, func(n ast.Node) bool {
		// 関数宣言ノードを探す
		if funcDecl, ok := n.(*ast.FuncDecl); ok {
			if funcDecl.Recv != nil {
				// メソッドの場合（Recvが存在する）
				fmt.Printf("  Method: %s (Receiver: %s)\n", funcDecl.Name.Name, getReceiverName(funcDecl.Recv))
			} else {
				// 通常の関数の場合
				fmt.Printf("  Function: %s\n", funcDecl.Name.Name)
				if strings.HasPrefix(funcDecl.Name.Name, "New") {
					funcArray[funcDecl.Name.Name] = struct{}{}
				}
			}
		}

		genDecl, ok := n.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			return true
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			// Check if the type is a struct
			if _, ok := typeSpec.Type.(*ast.StructType); ok {
				fmt.Printf("  Struct: %s\n", typeSpec.Name.Name)
				classArray = append(classArray, typeSpec.Name.Name)
			}

		}

		return true
	})
	fmt.Println("")

	// クラスをループして、 New* があったらカウントする
	for _, v := range classArray {
		fn := "New" + v
		if _, ok := funcArray[fn]; ok {
			fmt.Println("あった！", fn, v)
			count++
		}
	}

	return count
}

// レシーバ名を取得するヘルパー関数
func getReceiverName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	// レシーバの型名を取得
	switch t := recv.List[0].Type.(type) {
	case *ast.Ident:
		return t.Name // 例: Hoge
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return "*" + ident.Name // 例: *Hoge
		}
	}
	return "unknown"
}

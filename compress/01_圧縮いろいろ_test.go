package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

/*
実行
 go test -benchmem -bench .
*/

var content string
var sizeZlib int
var sizeDeflate int
var sizeGzip int

func TestMain(m *testing.M) {
	files := []string{"test1", "test2", "test3"}

	for _, fileName := range files {
		// content = "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz" //raw data
		bytes, _ := os.ReadFile(fileName)
		content = string(bytes)

		fmt.Println("\n", fileName)
		m.Run()
		fmt.Println("size: base", len(content), "Zlib:", sizeZlib, "Deflate", sizeDeflate, "Gzip", sizeGzip)
	}
}

func BenchmarkCompressZlib(b *testing.B) {
	b.ResetTimer()
	var bb *bytes.Buffer
	for i := 0; i < b.N; i++ {
		bb, _ = compressZlib(bytes.NewBufferString(content))
	}
	sizeZlib = len(bb.Bytes())
}

func BenchmarkCompressDeflate(b *testing.B) {
	b.ResetTimer()
	var bb *bytes.Buffer
	for i := 0; i < b.N; i++ {
		bb, _ = compressDeflate(bytes.NewBufferString(content))
	}
	sizeDeflate = len(bb.Bytes())
}

func BenchmarkCompressGzip(b *testing.B) {
	b.ResetTimer()
	var bb *bytes.Buffer
	for i := 0; i < b.N; i++ {
		bb, _ = compressGzip(bytes.NewBufferString(content))
	}
	sizeGzip = len(bb.Bytes())
}

func BenchmarkExtractZlib(b *testing.B) {
	zr, _ := compressGzip(bytes.NewBufferString(content))
	b.ResetTimer()
	// for range b.N {
	for i := 0; i < b.N; i++ {
		extractGzip(zr)
	}
}
func BenchmarkExtractDeflate(b *testing.B) {
	zr, _ := compressDeflate(bytes.NewBufferString(content))
	b.ResetTimer()
	// for range b.N {
	for i := 0; i < b.N; i++ {
		extractDeflate(zr)
	}
}
func BenchmarkExtractGzip(b *testing.B) {
	zr, _ := compressGzip(bytes.NewBufferString(content))
	b.ResetTimer()
	// for range b.N {
	for i := 0; i < b.N; i++ {
		extractGzip(zr)
	}
}

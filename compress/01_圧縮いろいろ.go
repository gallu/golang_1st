package main

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"fmt"
	"io"
	"log"
	"os"
)

// https://text.baldanders.info/golang/compress-data/

/* Zlib */
func compressZlib(r io.Reader) (*bytes.Buffer, error) {
	buf := new(bytes.Buffer)
	zw := zlib.NewWriter(buf)
	defer zw.Close()

	if _, err := io.Copy(zw, r); err != nil {
		return buf, err
	}
	return buf, nil
}

func extractZlib(zr io.Reader) (io.Reader, error) {
	return zlib.NewReader(zr)
}

/* Deflate */
func compressDeflate(r io.Reader) (*bytes.Buffer, error) {
	buf := new(bytes.Buffer)
	zw, err := flate.NewWriter(buf, flate.BestCompression)
	if err != nil {
		return buf, err
	}
	defer zw.Close()

	if _, err := io.Copy(zw, r); err != nil {
		return buf, err
	}
	return buf, nil
}

func extractDeflate(zr io.Reader) (io.Reader, error) {
	return flate.NewReader(zr), nil
}

/* gzip */
func compressGzip(r io.Reader) (*bytes.Buffer, error) {
	buf := new(bytes.Buffer)
	zw, err := gzip.NewWriterLevel(buf, gzip.BestCompression)
	if err != nil {
		return buf, err
	}
	defer zw.Close()

	if _, err := io.Copy(zw, r); err != nil {
		return buf, err
	}
	return buf, nil
}

func extractGzip(zr io.Reader) (io.Reader, error) {
	return gzip.NewReader(zr)
}

/* メインロジック */
func main() {
	content := "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz" //raw data
	fmt.Println(content)
	//compress raw data
	// zr, err := compressZlib(bytes.NewBufferString(content))
	// zr, err := compressDeflate(bytes.NewBufferString(content))
	zr, err := compressGzip(bytes.NewBufferString(content))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	//display compressed data
	b := zr.Bytes()
	fmt.Printf("%d bytes: %v\n", len(b), b)

	//extract from compressed data
	// r, err := extractZlib(zr)
	// r, err := extractDeflate(zr)
	r, err := extractGzip(zr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	//display extracted data
	// io.Copy(os.Stdout, r)
	{
		b, err := io.ReadAll(r)
		if err != nil {
			log.Fatal(err)
		}
		s := string(b)
		fmt.Println(s)
	}
}

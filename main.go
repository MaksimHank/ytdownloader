package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/wader/goutubedl"
)

func main() {
	goutubedl.Path = "C:\\Windows\\yt-dlp.exe"
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("paste your link to the video: ")
	url, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err, "Error. Link is empty!")
	}
	url = strings.TrimSpace(url)

	result, err := goutubedl.New(context.Background(), url, goutubedl.Options{})
	if err != nil {
		log.Fatal(err, "Cannot start download")
	}

	downloadResult, err := result.Download(context.Background(), "bestaudio")
	if err != nil {
		log.Fatal(err, "Cannot download")
	}
	defer downloadResult.Close()

	outputFile, err := os.Create("audio.m4a")
	if err != nil {
		log.Fatal(err, "Cannot save the audio")
	}
	defer outputFile.Close()

	io.Copy(outputFile, downloadResult)
	log.Println("Audio is successfully saved")
}

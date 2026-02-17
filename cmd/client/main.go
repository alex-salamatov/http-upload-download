package main

import (
	//	"flag"
	"fmt"

	"github.com/alex-salamatov/http_upload_download/pkg/upldownl"
)

func main() {
	fmt.Println("Client for file upload started at :8079")

	// Command‑line flags
	//	uplfile := flag.String("file", ".", "file for upload")
	//	flag.Parse()

	//	upldownl.UploadFile(*uplfile)
	upldownl.UploadFile("../../../media/Muscat.png")
}

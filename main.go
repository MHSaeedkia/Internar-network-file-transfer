package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

func main() {
	localMachineIp := flag.String("mip", "", "ip of you machine in local network")
	flag.Parse()

	var filePath atomic.Value // store file path safely

	// Start CLI input goroutine
	go func() {
		time.Sleep(time.Second)
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("Enter absolute path of the file to serve (or empty to clear): ")
			if scanner.Scan() {
				input := scanner.Text()
				if input == "" {
					filePath.Store("")
					fmt.Println("No file selected. /file will return 404.")
				} else {
					absPath, err := filepath.Abs(input)
					if err != nil {
						fmt.Println("Invalid path:", err)
						continue
					}
					if _, err := os.Stat(absPath); os.IsNotExist(err) {
						fmt.Println("File does not exist")
						continue
					}
					filePath.Store(absPath)
					fmt.Println("File set to:", absPath)
				}
			} else {
				fmt.Println("Scanner error or EOF. Exiting input goroutine.")
				return
			}
		}
	}()

	// HTTP handler
	http.HandleFunc("/download", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		v := filePath.Load()
		if v == nil || v.(string) == "" {
			http.Error(w, "No file selected for download", http.StatusNotFound)
			return
		}

		absPath := v.(string)
		file, err := os.Open(absPath)
		if err != nil {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}
		defer file.Close()

		stat, err := file.Stat()
		if err != nil {
			http.Error(w, "Cannot read file info", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, stat.Name()))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", stat.Size()))

		http.ServeContent(w, r, stat.Name(), stat.ModTime(), file)
	})

	fmt.Printf("Server running on http://%s:8080/download\n", *localMachineIp)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// /Users/mohammadhasan/Documents/tech/OReilly-Designing-Data-Intensive-Applications.pdf

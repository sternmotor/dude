//   log := setupLogging(2)
//
//   log.Debug().Msg("This is a debug message")
//   log.Info().Msg("This is an info message")
//   log.Warn().Msg("This is a warning message")
//   log.Error().Msg("This is an error message")

package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"sync"
	"syscall"
)

const maxGoroutines = 16

func main() {
	dirPath := "/etc/" 

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, maxGoroutines)

	processDirectory(dirPath, &wg, semaphore)

	wg.Wait()
}

// * Semaphore Pattern: A buffered channel (semaphore) is used to limit the number
//   of concurrent goroutines. The channel's capacity is set to maxGoroutines.
// * Goroutine Management: Each time a new goroutine is started for processing a
//   directory, a token is sent into the semaphore channel. When the goroutine
//   completes its work, it retrieves (releases) a token from the channel.
// * WaitGroup: A sync.WaitGroup (wg) is used to wait for all goroutines to finish
//   before exiting the program.  Recursive Directory Processing: The function
// * processDirectory is called recursively for each subdirectory found.
// 
// This approach ensures that no more than maxGoroutines are running at any given
// time while still allowing for concurrent processing of directories.

func processDirectory(dirPath string, wg *sync.WaitGroup, semaphore chan struct{}) {

	semaphore <- struct{}{} // Acquire a token
	wg.Add(1)

	go func() {
		defer wg.Done()
		defer func() { <-semaphore }() // Release the token


		files, err := ioutil.ReadDir(dirPath)
		if err != nil {
			log.Printf("failed reading directory %s: %s", dirPath, err)
			return
		}

		for _, file := range files {

			var fileType string

			switch mode := file.Mode(); {

                case mode.IsDir():
                    fileType = "d"
                    // Process subdirectory
                    subDirPath := filepath.Join(dirPath, file.Name())
                    processDirectory(subDirPath, wg, semaphore) 
                case mode.IsRegular():
                    fileType = "f"
                default:
                    fileType = "o"
			}

            inodeNumber := 0
			if stat, ok := file.Sys().(*syscall.Stat_t); ok {

				if int(stat.Nlink) > 1 { // fmt.Printf("%+v\n", stat)

                    inodeNumber = int(stat.Ino)
                }
			}

			fmt.Printf("Name: %s/%s, Type: %s, Size: %d bytes, Inode: %d\n", dirPath, file.Name(), fileType, file.Size(), inodeNumber)

		}
	}()
}

package main

import (
	"bufio"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nfnt/resize"
)

func main() {

	// Create a file path handler channel
	imgProcessChan := make(chan string)

	maxSize := promptMaxSideLength()
	maxSizeString := strconv.FormatInt(int64(maxSize), 10)
	// If maxSize is 0, an error occurred, so exit the program
	if maxSize == 0 {
		return
	}

	dirPath, err := promptDirPath()
	if err != nil {
		fmt.Println("Error getting directory path:", err)
		return
	}

	totalSizeBefore, _ := dirSize(dirPath)

	// Create the output directory within the input directory
	outputDir := filepath.Join(dirPath, "resized", maxSizeString)
	err = os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		fmt.Println("Error creating output directory:", err)
		return
	}

	go getFileList(dirPath, imgProcessChan)

	// Process each file path
	for file := range imgProcessChan {
		fullPath := filepath.Join(dirPath, file)

		if !isFilePathImage(fullPath) {
			continue
		}

		err := resizeImage(fullPath, maxSize, outputDir)
		if err != nil {
			fmt.Printf("Skipping image: %s due to error", fullPath)
			continue
		}
	}

	totalSizeAfter, _ := dirSize(outputDir)

	// Print how many MB were saved
	totalSaved := totalSizeBefore - totalSizeAfter
	fmt.Printf("\nResize Complete! Your resized images are within the reized folder of the source directory")
	fmt.Printf("\nYou saved a total of %d MB or %.2f%%\n", totalSaved/1024/1024, float64(totalSaved)/float64(totalSizeBefore)*100)
	// Wait for user input before exiting
	fmt.Println("\nPress Enter to exit...")
	fmt.Scanln()
}

func promptDirPath() (string, error) {
	// Get the directory path from the user
	var dirPath string
	fmt.Print("Drag & drop the folder containing the images then press Enter: ")

	// Flush the input buffer to ensure prompt is displayed before reading input
	bufio.NewReader(os.Stdin).ReadBytes('\n')

	reader := bufio.NewReader(os.Stdin)
	dirPath, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading directory path:", err)
		return "", err
	}

	// Remove newline character at the end
	dirPath = strings.TrimSpace(dirPath)

	// Check if the directory path is enclosed in quotes and remove them if present
	if strings.HasPrefix(dirPath, "\"") && strings.HasSuffix(dirPath, "\"") {
		dirPath = dirPath[1 : len(dirPath)-1]
	}

	return dirPath, nil
}

func getFileList(dirPath string, c chan string) {
	// Print all the files in the dirPath with their full path
	files, err := os.ReadDir(dirPath)
	if err != nil {
		fmt.Println("Error reading input directory:", err)
		return
	}

	for _, file := range files {
		//skip directories
		if file.IsDir() {
			continue
		}
		c <- file.Name()
	}

	close(c)
}

func promptMaxSideLength() int {
	// Get the maximum dimension from the user
	var maxDimension int
	fmt.Print("Enter the maximum length of the longest side (in pixels): ")
	_, err := fmt.Scan(&maxDimension)
	if err != nil || maxDimension <= 0 {
		fmt.Println("Invalid input for maximum dimension. Please enter a positive number:", err)
		return 0
	}

	return maxDimension
}

func resizeImage(imgPath string, maxDimension int, outputDir string) error {
	maxSizeString := strconv.FormatInt(int64(maxDimension), 10)
	// Check if the file is an image (JPEG or PNG)
	ext := strings.ToLower(filepath.Ext(imgPath))

	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		return fmt.Errorf("unsupported file format: %s", imgPath)
	}

	// Open the file
	f, err := os.Open(imgPath)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}

	// Decode the image based on file extension
	var img image.Image
	switch ext {
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(f)
	case ".png":
		img, err = png.Decode(f)
	}
	f.Close()
	if err != nil {
		return fmt.Errorf("error decoding image: %w", err)
	}

	// Resize the image
	resizedImg := resize.Thumbnail(uint(maxDimension), uint(maxDimension), img, resize.Lanczos3)

	// Create the output file
	outFilePath := filepath.Join(outputDir, strings.TrimSuffix(filepath.Base(imgPath), filepath.Ext(imgPath))+"_resized_"+maxSizeString+ext)
	outFile, err := os.Create(outFilePath)
	if err != nil {
		return fmt.Errorf("error creating output file: %w", err)
	}

	// Encode and save the resized image
	switch ext {
	case ".jpg", ".jpeg":
		err = jpeg.Encode(outFile, resizedImg, nil)
	case ".png":
		err = png.Encode(outFile, resizedImg)
	}
	outFile.Close()
	if err != nil {
		return fmt.Errorf("error encoding image: %w", err)
	}

	fmt.Println("Resized", imgPath)

	return nil
}

func dirSize(directory string) (int64, error) {
	var size int64

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	return size, nil
}

func isFilePathImage(file string) bool {
	ext := strings.ToLower(filepath.Ext(file))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return false
	}
	return true
}

package main

import (
	"errors"
	"fmt"
	"github.com/wtolson/go-taglib"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func check(e error, failmsg string) {
	if e != nil {
		fmt.Println(failmsg)
		log.Fatal(e)
	}
}

func getInput() []string {
	allArgs := os.Args[1:]
	if len(allArgs) == 0 {
		log.Fatal("USAGE: tag_renamer DIRECTORY1 ...")
	}

	current_path, err := os.Getwd()
	check(err, "Could not get working directory. How did you manage to mess up that badly")
	paths := make([]string, len(allArgs))
	for i, arg := range allArgs {
		if strings.HasPrefix(arg, "/") {
			paths[i] = arg
			continue
		}
		paths[i] = filepath.Join(current_path, arg)
	}

	return paths
}

func openInitialDirectory(path string) {
	dir, err := os.Open(path)
	check(err, fmt.Sprintf("Could not open file/directory in openInitialDirectory:\n %s\n", filepath.Join(path, dir.Name())))

	dirstat, err := dir.Stat()
	check(err, fmt.Sprintf("Could not get stats for file/directory in openInitialDirectory:\n %s\n", filepath.Join(path, dir.Name())))

	switch mode := dirstat.Mode(); {
	case mode.IsRegular():
		fmt.Printf("later\n")
		renameFile(dir)
	case mode.IsDir():
		traverseDirectory(dir, path)

	}

}

func traverseDirectory(dir *os.File, fullpath string) {
	dirEntries, err := dir.ReadDir(0)
	check(err, fmt.Sprintf("Could not get direntries for directory %s\n", filepath.Join(fullpath, dir.Name())))
	for _, entry := range dirEntries {
		file, err := os.Open(filepath.Join(dir.Name(), entry.Name()))
		check(err, fmt.Sprintf("Could not open file/directory in traverseDirectory:\n %s\n", filepath.Join(dir.Name(), entry.Name())))
		switch entryType := entry.Type(); {
		case entryType.IsRegular():
			renameFile(file)
		case entryType.IsDir():
			traverseDirectory(file, filepath.Join(fullpath, dir.Name()))
		}
	}
	defer dir.Close()

}

func renameFile(file *os.File) {
	defer file.Close()
	// fmt.Printf("Received file: %s\n", file.Name())
	fstat, err := file.Stat()
	check(err, fmt.Sprintf("could not get file stats for %s in renameFile\n", file.Name()))
	// fmt.Printf("Received file: %s\n", fstat.Name())
	if !isMusicFile(fstat) {
		return
	}
	// fmt.Printf("Received file: %s\n", file.Name())
	fmt.Printf("Received music file: %s\n", fstat.Name())
	newName, err := getNewFilename(file)
	if err != nil {
		fmt.Println("Taglib could not open file")
		return
	}
	fmt.Printf("New filename would be %s\n", newName)

}

func getFileExtension(fstat os.FileInfo) (string, error) {
	fname := fstat.Name()
	for i := len(fname) - 1; i >= 0; i-- {
		if fname[i] == '.' {
			return fname[i:], nil
		}
	}
	return "", errors.New("File does not have a file extension")
}

func isMusicFile(fstat os.FileInfo) bool {
	musicFileExtensions := []string{".mp3", ".m4a", ".mp4", ".flac", ".ogg", ".aac"}
	extension, err := getFileExtension(fstat)
	if err != nil {
		return false
	}
	if slices.Contains(musicFileExtensions, extension) {
		return true
	}
	return false

}

func getNewFilename(file *os.File) (string, error) {
	tgfile, err := taglib.Read(file.Name())
	if err != nil {
		// fmt.Printf("file %s cannot be opened by taglib\n", file.Name())
		return "", err
	}

	fstat, err := file.Stat()
	if err != nil {
		return "", err
	}
	fileExt, err := getFileExtension(fstat)
	if err != nil {
		return "", err
	}
	trackNumber := tgfile.Track()
	trackTitle := tgfile.Title()
	return fmt.Sprintf("%d - %s%s", trackNumber, trackTitle, fileExt), nil

}

func main() {
	paths := getInput()
	for _, p := range paths {
		// fmt.Printf("You passed in directory: %s\n", p)
		openInitialDirectory(p)
	}
}

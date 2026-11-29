package main

import (
	"errors"
	"fmt"
	"github.com/dhowden/tag"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var (
	helpArgs = []string{"-h", "--help"}
)

func check(e error, failmsg string) {
	if e != nil {
		fmt.Println(failmsg)
		log.Fatal(e)
	}
}

func printHelp(arg string) {
	if slices.Contains(helpArgs, arg) {
		fmt.Println("Usage: tagrenamer_go FILE1/DIRECTORY1 ...")
		fmt.Println("Renames files in the given directories according to their metadata.")
		fmt.Println("tagrenamer_go will also travel recursively through all given subdirectories of given directory.")
		fmt.Println("Renaming follows the structure: DISC-TRACK - TITLE.FILETYPE.")
		os.Exit(2)
	}
}

func getInput() []string {
	allArgs := os.Args[1:]
	if len(allArgs) == 0 {
		printHelp("-h")
	}

	current_path, err := os.Getwd()
	check(err, "Could not get working directory. How did you manage to mess up that badly")
	paths := make([]string, len(allArgs))
	for i, arg := range allArgs {
		printHelp(arg)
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

	// fmt.Printf("opened directory %s\n", path)
	switch mode := dirstat.Mode(); {
	case mode.IsRegular():
		fmt.Printf("later\n")
		renameFile(dir, path)
	case mode.IsDir():
		traverseDirectory(dir)
	}
}

func traverseDirectory(dir *os.File) {
	dirEntries, err := dir.ReadDir(0)
	check(err, fmt.Sprintf("Could not get direntries for directory %s\n", dir.Name()))

	// fmt.Printf("opened directory %s\n", dir.Name())
	for _, entry := range dirEntries {
		file, err := os.Open(filepath.Join(dir.Name(), entry.Name()))
		check(err, fmt.Sprintf("Could not open file/directory in traverseDirectory:\n %s\n", filepath.Join(dir.Name(), entry.Name())))

		switch entryType := entry.Type(); {
		case entryType.IsRegular():
			go renameFile(file, dir.Name())
		case entryType.IsDir():
			traverseDirectory(file)
		}
	}
	defer dir.Close()
}

func renameFile(file *os.File, fullpath string) {
	defer file.Close()
	newName, err := getNewFilename(file)
	if err != nil {
		// fmt.Println("Taglib could not open file")
		return
	}
	if newName == file.Name() {
		return
	}
	err = os.Rename(file.Name(), filepath.Join(fullpath, newName))
	if err != nil {
		// fmt.Printf("Could not rename file %s\n", newName)
		fmt.Printf("Could not rename file %s\n", filepath.Join(fullpath, newName))
		return
	}
}

func getFileExtension(file *os.File) (string, error) {
	fname := file.Name()
	for i := len(fname) - 1; i >= 0; i-- {
		if fname[i] == '.' {
			return fname[i+1:], nil
		}
	}
	return "", errors.New("File does not have a file extension")
}

func getNewFilename(file *os.File) (string, error) {
	tags, err := tag.ReadFrom(file)
	if err != nil {
		return "", err
	}

	disc, totalDiscs := tags.Disc()
	track, _ := tags.Track()
	title := tags.Title()
	title = strings.ReplaceAll(title, "/", "-")
	filetype := tags.FileType()
	var newfiletype string
	if filetype == "" {
		newfiletype, err = getFileExtension(file)
		if err != nil {
			return "", err
		}
	} else {
		newfiletype = strings.ToLower(string(filetype))

	}

	var newname string
	if totalDiscs == 0 || totalDiscs == 1 {
		newname = fmt.Sprintf("%02d - %s.%s", track, title, newfiletype)
	} else {
		newname = fmt.Sprintf("%02d-%02d - %s.%s", disc, track, title, newfiletype)
	}

	return newname, nil
}

func main() {
	paths := getInput()
	for _, p := range paths {
		openInitialDirectory(p)
	}
}

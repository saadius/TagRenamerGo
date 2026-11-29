package main

import (
	// "errors"
	"fmt"
	"github.com/dhowden/tag"
	"log"
	"os"
	"path/filepath"
	// "slices"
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
		renameFile(dir, path)
	case mode.IsDir():
		traverseDirectory(dir, path)

	}

}

func traverseDirectory(dir *os.File, fullpath string) {
	// fmt.Printf("Directory: %s\n", dir.Name())
	dirEntries, err := dir.ReadDir(0)
	// check(err, fmt.Sprintf("Could not get direntries for directory %s\n", filepath.Join(fullpath, dir.Name())))
	check(err, fmt.Sprintf("Could not get direntries for directory %s\n", filepath.Join(fullpath, dir.Name())))
	for _, entry := range dirEntries {
		file, err := os.Open(filepath.Join(dir.Name(), entry.Name()))
		check(err, fmt.Sprintf("Could not open file/directory in traverseDirectory:\n %s\n", filepath.Join(dir.Name(), entry.Name())))
		switch entryType := entry.Type(); {
		case entryType.IsRegular():
			renameFile(file, dir.Name())
		case entryType.IsDir():
			traverseDirectory(file, dir.Name())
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
	// fmt.Printf("New filename would be %s\n", newName)
	// err = os.Rename(file.Name(), newName)
	err = os.Rename(file.Name(), filepath.Join(fullpath, newName))
	if err != nil {
		// fmt.Printf("Could not rename file %s\n", newName)
		fmt.Printf("Could not rename file %s\n", filepath.Join(fullpath, newName))
		return
	}
}

func getNewFilename(file *os.File) (string, error) {
	tags, err := tag.ReadFrom(file)
	if err != nil {
		return "", err
	}
	disc, totalDiscs := tags.Disc()
	track, _ := tags.Track()
	title := tags.Title()
	filetype := tags.FileType()
	newfiletype := strings.ToLower(string(filetype))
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

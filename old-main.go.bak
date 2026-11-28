package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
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

	// fmt.Printf("You provided %d arguments\n", len(allArgs))
	// fmt.Println("They are:")
	// for _, arg := range allArgs {
	// 	fmt.Println(arg)
	// }

	current_path, err := os.Getwd()
	check(err, "Could not get working directory. How did you manage to mess up that badly")
	paths := make([]string, len(allArgs))
	for i, arg := range allArgs {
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
		// file, err := os.Open(filepath.Join(fullpath, dir.Name(), entry.Name()))
		file, err := os.Open(filepath.Join(dir.Name(), entry.Name()))
		// fmt.Printf("fullpath is %s,\ndir.Name() is %s\nentry.Name() is %s\n", fullpath, dir.Name(), entry.Name())
		// check(err, fmt.Sprintf("Could not open file/directory in traverseDirectory:\n %s\n", filepath.Join(fullpath, dir.Name(), entry.Name())))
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
	fmt.Printf("Received file: %s\n", file.Name())

}

func main() {
	paths := getInput()
	for _, p := range paths {
		// fmt.Printf("You passed in directory: %s\n", p)
		openInitialDirectory(p)
	}
}

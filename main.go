package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"sort"
	"strings"
	"time"
)


type Config struct {
	Long      bool     
	All       bool     
	Recursive bool     
	Reverse   bool     
	Time      bool     
	Paths     []string
}

func main() {
	config := parseFlags()
	
	if len(config.Paths) == 0 {
		config.Paths = []string{"."}
	}
	
	for i, path := range config.Paths {
		if i > 0 {
			fmt.Println()
		}
		if len(config.Paths) > 1 {
			fmt.Printf("%s:\n", path)
		}
		showFiles(path, config)
	}
}

func parseFlags() *Config {
	config := &Config{}
	args := os.Args[1:]
	
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			for _, flag := range arg[1:] {
				switch flag {
				case 'l':
					config.Long = true
				case 'a':
					config.All = true
				case 'R':
					config.Recursive = true
				case 'r':
					config.Reverse = true
				case 't':
					config.Time = true
				}
			}
		} else {
			
			config.Paths = append(config.Paths, arg)
		}
	}
	return config
}

func showFiles(path string, config *Config) {
	files, err := os.ReadDir(path)
	if err != nil {
		fmt.Printf("خطأ: %v\n", err)
		return
	}
	
	var fileList []fs.FileInfo
	
	for _, file := range files {
		if !config.All && strings.HasPrefix(file.Name(), ".") {
			continue
		}
		
		info, err := file.Info()
		if err == nil {
			fileList = append(fileList, info)
		}
	}
	
	sortFiles(fileList, config)
	
	if config.Long {
		showLongFormat(fileList)
	} else {
		showShortFormat(fileList)
	}
	
	// العرض التكراري
	if config.Recursive {
		for _, info := range fileList {
			if info.IsDir() && info.Name() != "." && info.Name() != ".." {
				fmt.Printf("\n%s/%s:\n", path, info.Name())
				newPath := path + "/" + info.Name()
				if path == "." {
					newPath = info.Name()
				}
				showFiles(newPath, config)
			}
		}
	}
}

func sortFiles(files []fs.FileInfo, config *Config) {
	if config.Time {
		sort.Slice(files, func(i, j int) bool {
			if config.Reverse {
				return files[i].ModTime().Before(files[j].ModTime())
			}
			return files[i].ModTime().After(files[j].ModTime())
		})
	} else {
		sort.Slice(files, func(i, j int) bool {
			if config.Reverse {
				return files[i].Name() > files[j].Name()
			}
			return files[i].Name() < files[j].Name()
		})
	}
}

func showShortFormat(files []fs.FileInfo) {
	for _, file := range files {
		if file.IsDir() {
			fmt.Printf("\033[34m%-20s\033[0m ", file.Name()) // أزرق للمجلدات
		} else {
			fmt.Printf("%-20s ", file.Name())
		}
	}
	fmt.Println()
}

func showLongFormat(files []fs.FileInfo) {
	for _, file := range files {
		perms := getPermissions(file)
		
		owner := getCurrentUser()
		group := getCurrentUser()
		
		size := file.Size()
		
		timeStr := formatTime(file.ModTime())
		
		name := file.Name()
		if file.IsDir() {
			name = fmt.Sprintf("\033[34m%s\033[0m", name) // أزرق
		}
		
		fmt.Printf("%s %3d %-8s %-8s %8d %s %s\n",
			perms, 1, owner, group, size, timeStr, name)
	}
}

func getPermissions(info fs.FileInfo) string {
	mode := info.Mode()
	perms := make([]byte, 10)
	
	if mode.IsDir() {
		perms[0] = 'd'
	} else if mode&fs.ModeSymlink != 0 {
		perms[0] = 'l'
	} else {
		perms[0] = '-'
	}
	
	if mode&0400 != 0 {
		perms[1] = 'r'
	} else {
		perms[1] = '-'
	}
	if mode&0200 != 0 {
		perms[2] = 'w'
	} else {
		perms[2] = '-'
	}
	if mode&0100 != 0 {
		perms[3] = 'x'
	} else {
		perms[3] = '-'
	}
	
	if mode&0040 != 0 {
		perms[4] = 'r'
	} else {
		perms[4] = '-'
	}
	if mode&0020 != 0 {
		perms[5] = 'w'
	} else {
		perms[5] = '-'
	}
	if mode&0010 != 0 {
		perms[6] = 'x'
	} else {
		perms[6] = '-'
	}
	
	if mode&0004 != 0 {
		perms[7] = 'r'
	} else {
		perms[7] = '-'
	}
	if mode&0002 != 0 {
		perms[8] = 'w'
	} else {
		perms[8] = '-'
	}
	if mode&0001 != 0 {
		perms[9] = 'x'
	} else {
		perms[9] = '-'
	}
	
	return string(perms)
}

func getCurrentUser() string {
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return "user"
}

func formatTime(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)
	
	if diff > 24*time.Hour*180 {
		return t.Format("Jan _2  2006")
	}
	
	return t.Format("Jan _2 15:04")
}
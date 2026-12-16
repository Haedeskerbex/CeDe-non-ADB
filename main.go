package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed extension/*
var assets embed.FS

const origin = "chrome-extension://liijajbjhpldhciglnnaganimcnbeobi/"
const hostName = "org.cede.remote"

func rootPath() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			return "", fmt.Errorf("LOCALAPPDATA is missing")
		}
		return filepath.Join(base, "CeDeRemote"), nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "cede-remote"), err
}
func write(path string, b []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".install-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(mode)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func register(root string, remove bool) error {
	manifest := hostName + ".json"
	data, err := json.MarshalIndent(result{"name": hostName, "description": "CeDe Remote helper", "type": "stdio", "path": filepath.Join(root, executable("cede-host")), "allowed_origins": []string{origin}}, "", "  ")
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		path := filepath.Join(root, manifest)
		if !remove {
			if err = write(path, data, 0600); err != nil {
				return err
			}
		}
		reg := filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe")
		for _, browser := range []string{"Google\\Chrome", "Microsoft\\Edge", "Chromium", "BraveSoftware\\Brave-Browser"} {
			key := "HKCU\\Software\\" + browser + "\\NativeMessagingHosts\\" + hostName
			if remove {
				if exec.Command(reg, "query", key).Run() != nil {
					continue
				}
				err = exec.Command(reg, "delete", key, "/f").Run()
			} else {
				err = exec.Command(reg, "add", key, "/ve", "/d", path, "/f").Run()
			}
			if err != nil {
				return fmt.Errorf("registry update for %s failed: %w", browser, err)
			}
		}
		return nil
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dirs := []string{"BraveSoftware/Brave-Browser", "google-chrome", "microsoft-edge", "chromium"}
	if runtime.GOOS == "darwin" {
		dirs = []string{"BraveSoftware/Brave-Browser", "Google/Chrome", "Microsoft Edge", "Chromium"}
	}
	for _, dir := range dirs {
		path := filepath.Join(config, dir, "NativeMessagingHosts", manifest)
		if remove {
			err = os.Remove(path)
			if os.IsNotExist(err) {
				continue
			}
		} else {
			err = write(path, data, 0600)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func install(root string) error {
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	bin, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	if err = write(filepath.Join(root, executable("cede-host")), bin, 0700); err != nil {
		return err
	}
	files, err := assets.ReadDir("extension")
	if err != nil {
		return err
	}
	for _, file := range files {
		content, err := assets.ReadFile("extension/" + file.Name())
		if err != nil {
			return err
		}
		if err = write(filepath.Join(root, "extension", file.Name()), content, 0600); err != nil {
			return err
		}
	}
	return register(root, false)
}

func main() {
	root, err := rootPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "chrome-extension://") {
		if os.Args[1] != origin {
			os.Exit(1)
		}
		if serve(os.Stdin, os.Stdout, root) != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--remove" {
		if err = register(root, true); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("Registrations removed. Remove CeDe (non-ADB) in your browsers and delete", root)
		return
	}
	input := bufio.NewReader(os.Stdin)
	fmt.Println("CeDe (non-ADB) 0.2.0  /  Send links to Android TV")
	fmt.Println("Installing for Brave, Chrome, Edge and Chromium for this user.")
	err = install(root)
	if err != nil {
		fmt.Println("Setup stopped:", err)
	} else {
		fmt.Println("\nInstalled. Open brave://extensions, chrome://extensions or edge://extensions.")
		fmt.Println("Updating? Click Reload on CeDe (non-ADB). Your saved TV stays selected.")
		fmt.Println("New install? Enable Developer mode, choose Load unpacked and select:")
		fmt.Println(filepath.Join(root, "extension"))
		if runtime.GOOS == "darwin" {
			fmt.Println("Press Cmd+Shift+G to paste the folder path.")
		} else if runtime.GOOS == "linux" {
			fmt.Println("Press Ctrl+L to paste the folder path.")
		}
	}
	fmt.Print("\nPress Enter to close. ")
	input.ReadString('\n')
	if err != nil {
		os.Exit(1)
	}
}

func executable(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

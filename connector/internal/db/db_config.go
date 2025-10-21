package db

import (
	"bufio"
	"log"
	"os"
	"strings"
)

var (
	host     string
	port     string
	user     string
	password string
	name     string
)

func LoadDBConfigFromFile(filepath string) {
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatalf("Failed to open config file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		switch strings.TrimSpace(parts[0]) {
		case "DB_HOST":
			host = strings.TrimSpace(parts[1])
		case "DB_PORT":
			port = strings.TrimSpace(parts[1])
		case "DB_USER":
			user = strings.TrimSpace(parts[1])
		case "DB_PASSWORD":
			password = strings.TrimSpace(parts[1])
		case "DB_NAME":
			name = strings.TrimSpace(parts[1])
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}
}

func GetDBHost() string {
	return host
}

func GetDBPort() string {
	return port
}

func GetDBUser() string {
	return user
}

func GetDBPassword() string {
	return password
}

func GetDBName() string {
	return name
}

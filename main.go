package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

// --- THE ENGINE (MEMORY) ---
var store = make(map[string]string)
var mutex = &sync.RWMutex{} // Locks to prevent race conditions

// --- THE STORAGE (DISK) ---
const AOFFile = "flash.aof" // Append Only File

// writeToLog saves a command to disk so we can restore it later
func writeToLog(command string) {
	f, err := os.OpenFile(AOFFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println("Error writing to log:", err)
		return
	}
	defer f.Close()
	if _, err := f.WriteString(command + "\n"); err != nil {
		log.Println("Error appending to log:", err)
	}
}

// loadFromLog reads the file on startup to restore the database
func loadFromLog() {
	f, err := os.Open(AOFFile)
	if os.IsNotExist(err) {
		return // File doesn't exist yet, that's fine
	}
	if err != nil {
		log.Fatal("Error loading log:", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	fmt.Println("🔄 Replaying transaction log...")
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) >= 3 && parts[0] == "SET" {
			store[parts[1]] = parts[2]
		}
	}
	fmt.Println("✅ Database restored from disk!")
}

// --- THE NETWORK (TCP) ---
func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		// 1. Read raw bytes from the socket until newline
		message, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Println("Connection error:", err)
			}
			return
		}

		// 2. Parse the command (Trim spaces and split by space)
		message = strings.TrimSpace(message)
		parts := strings.Fields(message)
		if len(parts) == 0 {
			continue
		}

		command := strings.ToUpper(parts[0])

		// 3. Execute Logic
		switch command {
		case "SET":
			if len(parts) < 3 {
				conn.Write([]byte("ERROR: Usage SET <key> <value>\n"))
				continue
			}
			key, val := parts[1], parts[2]

			mutex.Lock() // LOCK the memory so no one else can write
			store[key] = val
			mutex.Unlock() // UNLOCK

			// Persist to disk
			writeToLog(fmt.Sprintf("SET %s %s", key, val))
			conn.Write([]byte("OK\n"))

		case "GET":
			if len(parts) < 2 {
				conn.Write([]byte("ERROR: Usage GET <key>\n"))
				continue
			}
			key := parts[1]

			mutex.RLock() // READ LOCK (allows multiple readers, blocks writers)
			val, exists := store[key]
			mutex.RUnlock()

			if !exists {
				conn.Write([]byte("(nil)\n"))
			} else {
				conn.Write([]byte(val + "\n"))
			}

		case "DEL":
             if len(parts) < 2 {
                conn.Write([]byte("ERROR: Usage DEL <key>\n"))
                continue
            }
            key := parts[1]
            mutex.Lock()
            delete(store, key)
            mutex.Unlock()
            writeToLog(fmt.Sprintf("DEL %s", key)) // Log the deletion too!
            conn.Write([]byte("OK\n"))

		default:
			conn.Write([]byte("UNKNOWN COMMAND\n"))
		}
	}
}

func main() {
	// 1. Restore data from previous session
	loadFromLog()

	// 2. Start TCP Server
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal("Error starting TCP server:", err)
	}
	defer listener.Close()

	fmt.Println("🚀 FlashKV Database is running on port 9000")

	// 3. Accept Connections Loop
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Connection error:", err)
			continue
		}
		// Handle every user in a separate Thread (Goroutine)
		go handleConnection(conn)
	}
}

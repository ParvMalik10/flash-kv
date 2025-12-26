# FlashKV (In-Memory Key-Value Store)

A lightweight, persistent Key-Value store built in **Go** that communicates over raw **TCP sockets**. It mimics the core architecture of **Redis**, featuring in-memory storage with disk persistence.

## 🚀 Engineering Highlights

* **Raw TCP Protocol:** Bypasses HTTP overhead by reading/writing raw bytes directly from the socket, optimizing for low-latency communication.
* **Concurrency Safe:** Utilizes **Go Routines** to handle multiple clients simultaneously and **Sync.RWMutex** (Read-Write Locks) to ensure thread safety during concurrent reads and writes.
* **Durability (WAL):** Implements a **Write-Ahead Log (AOF)**. Every write command (`SET`, `DEL`) is appended to a file (`flash.aof`) immediately. On startup, the server replays this log to restore the state, ensuring data survives crashes.

## 🛠 Tech Stack

* **Language:** Go (Golang)
* **Networking:** `net` package (TCP)
* **Concurrency:** Goroutines, Channels, WaitGroups
* **I/O:** Buffered Readers/Writers for performance

## ⚙️ How to Run

1.  **Start the Server:**
    ```bash
    go run main.go
    ```
    *Server runs on port 9000.*

2.  **Connect as a Client:**
    You can use `netcat` (nc) or `telnet` to send raw commands.
    ```bash
    nc localhost 9000
    ```

## 🧪 Supported Commands

| Command | Usage | Description |
| :--- | :--- | :--- |
| **SET** | `SET key value` | Saves a key-value pair to memory and disk. |
| **GET** | `GET key` | Retrieves the value from memory. |
| **DEL** | `DEL key` | Removes the key and logs the deletion. |

### Example Session
```text
> SET user_1 stripe_candidate
OK
> GET user_1
stripe_candidate

# Go Redis Clone

This project is a basic implementation of a Redis-like server written in Go. It handles client connections, parses the Redis Serialization Protocol (RESP), and processes a subset of common Redis commands, managing data in-memory.

## Description

This application functions as an in-memory key-value and hash store, exposing a network interface compatible with the Redis Serialization Protocol (RESP). It is designed to demonstrate core Redis functionalities, including data storage for strings and hashes, and concurrent client handling, all implemented using Go.

## Features

*   **RESP Protocol Support:** Implements parsing and serialization of the Redis Serialization Protocol (RESP) for communication between the server and clients.
*   **Core Redis Commands:** Supports a set of fundamental Redis commands:
    *   `PING`: Responds with `PONG` or a message.
    *   `SET`: Sets a string value for a given key.
    *   `GET`: Retrieves the string value associated with a key.
    *   `HSET`: Sets a field-value pair within a hash.
    *   `HGET`: Retrieves the value of a field from a hash.
    *   `HGETALL`: Retrieves all field-value pairs from a hash.
    *   `HELLO`: Provides server information (version, protocol).
    *   `CLIENT`: Basic client information command (e.g., `CLIENT SETINFO`).
*   **In-Memory Data Storage:** Provides volatile in-memory storage for string key-value pairs and hash data structures.
*   **Concurrent Client Handling:** Capable of managing multiple client connections simultaneously using Go's concurrency features.
*   **Standard Redis Port:** Listens for incoming connections on the default Redis port `6379`.

## Installation

To get the Go Redis Clone server up and running, follow these steps:

1.  **Prerequisites:** Ensure you have Go installed on your system. The project specifies Go `1.25.5`.

2.  **Clone the repository:**
    ```bash
    git clone https://github.com/redis-clone.git
    cd redis-clone
    ```

3.  **Download dependencies:**
    ```bash
    go mod tidy
    ```

4.  **Build the application (optional):**
    You can build an executable for the server:
    ```bash
    go build -o redis-clone
    ```

## Usage

Once installed, you can start the server and interact with it using a Redis client.

1.  **Start the server:**
    If you built the application, run the executable:
    ```bash
    ./redis-clone
    ```
    Alternatively, you can run it directly from the source code:
    ```bash
    go run .
    ```
    The server will start and print a message indicating it's listening on port `6379`.

2.  **Connect with a Redis client:**
    You can use a standard Redis CLI client (or any RESP-compatible client) to connect to the server:
    ```bash
    redis-cli -p 6379
    ```

3.  **Execute commands:**
    Once connected, you can issue any of the supported Redis commands:
    ```
    PING
    PONG

    SET mykey "Hello, Redis!"
    OK

    GET mykey
    "Hello, Redis!"

    HSET myhash field1 value1 field2 value2
    OK

    HGET myhash field1
    "value1"

    HGETALL myhash
    1) "field1"
    2) "value1"
    3) "field2"
    4) "value2"

    HELLO
    1) "server"
    2) "redis"
    3) "version"
    4) "7.0.0"
    5) "proto"
    6) "2"
    ```

## Folder Structure Explanation

*   `main.go`: The main application entry point. It sets up the TCP listener on port `6379`, accepts incoming client connections, and dispatches them to handler functions for processing.
*   `handler.go`: Contains the core logic for processing various Redis commands. It defines the `Handlers` map that maps command names to their respective Go functions, and manages the in-memory data structures (`SETs` for strings and `HSETs` for hashes) using read-write mutexes for concurrency control.
*   `resp.go`: Implements the Redis Serialization Protocol (RESP). This file includes structures and methods for reading incoming RESP data from clients and marshaling Go `Value` types back into RESP format for sending responses.
*   `go.mod`: The Go module definition file. It specifies the module path (`github.com/redis-clone`), the Go version used (`1.25.5`), and lists all direct and indirect external dependencies required by the project.
*   `dump.rdb`: An example Redis RDB snapshot file. This file contains serialized data from a Redis instance, showing typical keys and values such as Redis version, metadata, and worker pool configurations for queues like `emailQueue`, `ai_summaryQueue`, and `ai_embeddings_queue`, along with associated job names.

## Technologies

*   **Go**: The primary programming language used for the server implementation (`1.25.5`).
*   **Redis Serialization Protocol (RESP)**: The communication protocol implemented for client-server interaction.
*   **Standard Go Libraries**: Utilizes `net` for TCP networking, `bufio` for efficient buffered I/O, `sync` for concurrency primitives like `RWMutex`, and `strconv` for type conversions.
*   **External Go Modules**:
    *   `cloud.google.com/go` (and related sub-modules for `auth`, `compute/metadata`)
    *   `github.com/EsanSamuel/go-readme-generator`
    *   `github.com/golang/groupcache`
    *   `github.com/google/go-cmp`
    *   `github.com/google/s2a-go`
    *   `github.com/googleapis/enterprise-certificate-proxy`
    *   `github.com/gorilla/websocket`
    *   `github.com/joho/godotenv`
    *   `github.com/mbndr/figlet4go`
    *   `go.opencensus.io`
    *   `golang.org/x/crypto`, `golang.org/x/net`, `golang.org/x/sys`, `golang.org/x/text`
    *   `google.golang.org/genai` (and `google.golang.org/genproto/googleapis/rpc`, `google.golang.org/grpc`, `google.golang.org/protobuf`)
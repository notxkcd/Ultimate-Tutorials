# PHASE 1 — Getting Started

Before we write code, we must set up our tools. Go’s toolchain is one of its greatest strengths—it is a single executable that handles everything from building and testing to formatting and documentation.

### Installing Go
Visit [go.dev/dl](https://go.dev/dl) and download the installer for your system. Once installed, verify it by opening your terminal and typing:
```bash
go version
```
If you see a version number, you are ready.

### The `go` toolchain
The `go` command is your primary interface. Some common commands you will use:
- `go run`: Compiles and runs a program immediately (useful for development).
- `go build`: Compiles the code into a standalone binary.
- `go fmt`: Automatically formats your code to the Go standard (no more arguing about tabs vs. spaces).
- `go env`: Shows your current Go environment variables.

### Your First Program
Create a directory for your project:
```bash
mkdir hello
cd hello
go mod init hello
```
The `go mod init` command creates a `go.mod` file, which tracks your project's dependencies. We will talk more about this later. Now, create a file named `main.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Gopher.")
}
```

### Running vs. Building
To run it quickly:
```bash
go run main.go
```
To create a binary you can give to someone else:
```bash
go build main.go
./main
```

### Why does this exist?
The `go` tool exists to remove the friction of development. In other languages, you might need a separate build tool (like Maven or Make) and a separate formatter (like Prettier). Go includes these in the core language to ensure a unified experience.

### Why is it done this way?
Go produces a "static binary." This means that when you run `go build`, all the libraries your program needs are packed into that one file. You can copy that file to a server, and it will run without needing Go (or any other libraries) installed on that server.

### Why does this matter in real systems?
Deployment becomes trivial. You don't have to worry about "it works on my machine but not on the server" because the server doesn't have the right version of a library. The binary is self-contained.

### The `go env`
If you ever run into issues with where Go looks for files, run `go env`. The two most important variables are:
- `GOROOT`: Where the Go SDK itself is installed.
- `GOPATH`: Where your downloaded packages and compiled binaries live.
In modern Go, you rarely need to touch these, but it is good to know they exist.

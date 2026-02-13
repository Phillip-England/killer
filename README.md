# killer

A cross-platform CLI tool that kills processes running on a given port.

## Install

Requires Go 1.25.3+.

```sh
go install github.com/phillip-england/killer@latest
```

Or build from source:

```sh
go build -o killer .
```

## Usage

```sh
killer <port>
```

### Examples

```sh
# Kill whatever is running on port 8080
killer 8080

# Kill a process on port 3000
killer 3000
```

## How it works

- **macOS/Linux** - Uses `lsof` to find PIDs on the port, then `kill -9` to terminate them.
- **Windows** - Uses `netstat` to find PIDs on the port, then `taskkill /F` to terminate them.

Duplicate PIDs are filtered so each process is only killed once.

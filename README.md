# qsmod

A command-line tool for modifying query parameters in URLs from standard input. It supports deduplication, appending or replacing values, and optional encoding control.

## Features
- Deduplicate URLs based on host, path, and query parameter names
- Optionally ignore the path for deduplication
- Replace or append query parameter values
- Optionally disable URL encoding for query values

## Usage
Pipe URLs into `qsmod` and specify options:

```sh
cat urls.txt | ./qsmod [flags] <value>
```

### Flags
- `-a` : Append the value instead of replacing it
- `--ignore-path` : Ignore the path when considering duplicates
- `--no-encode` : Do not URL encode query values (keep them raw)

### Example
Replace all query values with "test":
```sh
cat urls.txt | ./qsmod test
```

Append "123" to all query values:
```sh
cat urls.txt | ./qsmod -a 123
```

Ignore path for deduplication:
```sh
cat urls.txt | ./qsmod --ignore-path test
```

Disable encoding:
```sh
cat urls.txt | ./qsmod --no-encode test
```

## Installation
### Build from source
```sh
git clone https://github.com/saeed0xf/qsmod.git
cd qsmod
go build -o qsmod main.go
```

### Install directly using Go
```sh
go install github.com/saeed0xf/qsmod@latest
```

## License
MIT

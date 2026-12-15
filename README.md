# Mapgo

A lightweight TCP port scanner written in Go.

Mapgo scans a target for open TCP ports, identifies services using a bundled port-to-service database, and can export results as plain text, Markdown, or JSON.

## Features

- TCP connect scanning
- Top 1,024 TCP ports by default, ranked by service frequency
- Custom single-port and port-range selection
- Concurrent scanning with a limit of 100 simultaneous connections
- Live terminal progress bar showing scan completion and open-port count
- Service-name lookup from the bundled database
- Plain text, Markdown, and JSON output
- No external runtime dependencies

## Installation

### Fedora

Mapgo is available through the [Nythal COPR repository](https://copr.fedorainfracloud.org/coprs/nythal/mango/).

Enable the repository and install Mapgo:

```sh
sudo dnf copr enable nythal/mango
sudo dnf install mapgo
```

Update Mapgo along with your other packages:

```sh
sudo dnf upgrade
```

### Other distributions

For distributions not covered by the COPR repository, install Mapgo with Go:

```sh
go install github.com/xNythal/mapgo@latest
```

Make sure your Go binary directory (usually `$(go env GOPATH)/bin`) is in your `PATH`.

## Building from source

Building Mapgo yourself requires **Go 1.26.11 or later**.

Clone the repository and build the executable:

```sh
git clone https://github.com/xNythal/mapgo.git
cd mapgo
go build -o mapgo .
```

## Usage

```text
mapgo [options] <target>
```

The target can be an IP address or a hostname.

### Options

| Option            | Description                                                                                  |
| ----------------- | -------------------------------------------------------------------------------------------- |
| `-p, --ports`     | Port, inclusive port range, or `all` to scan ports 1–65535.                                  |
| `-t, --top-ports` | Scan the top N TCP ports ranked by service frequency. Defaults to 1,024.                     |
| `-o, --output`    | Write results to a file. The extension selects the output format: `.txt`, `.md`, or `.json`. |
| `-h, --help`      | Show help.                                                                                   |

### Examples

Scan the default top 1,024 TCP ports:

```sh
mapgo 192.168.1.1
```

Scan a single port:

```sh
mapgo -p 443 example.com
```

Scan an inclusive port range:

```sh
mapgo -p 1-1024 192.168.1.1
```

Scan all TCP ports:

```sh
mapgo -p all 192.168.1.1
```

Scan the top 2,048 TCP ports:

```sh
mapgo -t 2048 192.168.1.1
```

Save results as JSON:

```sh
mapgo -o results.json example.com
```

Save results as Markdown:

```sh
mapgo -o results.md example.com
```

## Output

Only open ports are included in the results. Each result contains the port number, its state, and the service name when one is available in the bundled database. Ports without a known service name are reported as `unknown`.

When writing to a file, Mapgo determines the format from its extension:

- `.txt`: plain-text table
- `.md`: Markdown table
- `.json`: structured JSON

Without `-o`, plain-text results are printed to the terminal.

While scanning, Mapgo displays a live progress bar with the number of completed
ports, elapsed time, and open-port count. The progress display is written to
the terminal and is cleared when the scan finishes.

## Notes

- Mapgo uses TCP connection attempts; it is not a SYN scanner.
- A connection timeout is currently set to 500 milliseconds.
- The default port list is derived from the bundled service database's frequency values. It is not a claim that these ports are guaranteed to be open or relevant on a particular target.
- Scan only systems you own or have permission to assess.

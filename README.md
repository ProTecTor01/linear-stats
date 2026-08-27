# linear-stats

`linear-stats` reads one number per line from a text file. The zero-based line
number is used as `x`, and the number on that line is used as `y`. It prints the
least-squares linear regression line and the Pearson correlation coefficient in
the format required by the assignment.

## Requirements

- [Go 1.22 or newer](https://go.dev/dl/)

The program uses only the Go standard library and works on macOS, Linux, and
Windows.

## Run

Create a data file such as `data.txt`:

```text
189
113
121
114
145
110
```

From the project directory, run the same command in Terminal, Bash, PowerShell,
or Command Prompt:

```sh
go run . data.txt
```

Expected output for the example above:

```text
Linear Regression Line: y = -8.742857x + 153.857143
Pearson Correlation Coefficient: -0.5330331012
```

Paths containing spaces can be quoted on every supported operating system:

```sh
go run . "path/to/my data.txt"
```

On Windows, either `/` or `\` can be used in a path.

## Test

```sh
go test ./...
```

## Build

Build a native executable on the current operating system:

```sh
go build -o linear-stats .
```

On Windows, use an `.exe` suffix if desired:

```powershell
go build -o linear-stats.exe .
```

Run the built executable:

```sh
./linear-stats data.txt       # macOS or Linux
./linear-stats.exe data.txt   # Windows PowerShell
```

In Windows Command Prompt, run `linear-stats.exe data.txt`.

## Input validation

The file must contain at least two finite numeric values, one on each line. A
constant data set has no defined Pearson correlation and is reported as an
error. Errors are written to standard error and return a non-zero exit code.

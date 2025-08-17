# Git Bundle Backup 🗄️

A simple, flexible, and concurrent command-line tool for backing up Git repositories to portable `.bundle` files.

It allows you to centralize backups from various sources, like GitHub and other Git servers, into a single, organized directory structure.

## Features

*   **Multiple Sources**: Fetch repositories from different providers in a single run.
    *   ✅ **GitHub**: Back up all repositories accessible by a Personal Access Token.
    *   ✅ **Plain Git**: Back up any repository from a list of URLs.
*   **Full mirror backups**: Uses `git clone --mirror` to fetch all refs. ([docs](https://git-scm.com/docs/git-clone#git-clone-mirror))
*   **Efficient Updates**: Creates `.bundle` files ([docs](https://git-scm.com/docs/git-bundle)), which can be used to clone or update a repository. The tool skips backups for repositories that haven't been updated since the last backup.
*   **Concurrent Backups**: Uses a worker pool to back up multiple repositories in parallel, significantly speeding up the process.
*   **Secure**: Handles secrets (like API tokens) via environment variables, so you don't have to hardcode them in your configuration.
*   **Organized Output**: Stores backups in a clean directory structure: `output_dir/<provider>/<owner>/<repo_name>_<timestamp>.bundle`.
*   **Extensible**: Designed with a simple `Source` interface, making it straightforward to add support for other providers like GitLab or Bitbucket.

## Installation

1.  **Prerequisites**:
    *   Go (version 1.21 or newer)
    *   Git

2.  **Clone the repository**:
    ```sh
    git clone https://github.com/mscholtus/git-bundle-backup.git
    cd git-bundle-backup
    ```

3.  **Install dependencies**:
    ```sh
    go mod tidy
    ```

4.  **(Optional) Build the binary**:
    For easier use, you can compile the project into a single executable. This is recommended for regular use or in CI/CD environments.
    ```sh
    go build -o git-bundle-backup .
    ```
    This will create a `git-bundle-backup` file in the current directory. You can move this binary to a location in your `PATH` (e.g., `/usr/local/bin`) for system-wide access.

## Configuration

1.  **Create `config.yml`**:
    Copy the example configuration file:
    ```sh
    cp config.example.yml config.yml
    ```

2.  **Set Environment Variables**:
    For security, all secrets (tokens, passwords) are loaded from environment variables. Before running the tool, export the necessary variables in your terminal. The `config.yml` uses `${VAR_NAME}` syntax to reference them.

    ```sh
    export GITHUB_PAT="ghp_..."
    export SOME_REPO_PAT="..."
    ```

3.  **Edit `config.yml`**:
    Open `config.yml` and customize it to your needs. Specify the output directory, number of workers, and configure your repository sources. See `config.example.yml` for detailed examples.

## Usage

You can run the tool either directly from the source using `go run` (ideal for development) or as a compiled binary.

To start the backup process, run one of the following commands from the project's root directory. It will automatically look for `config.yml` in the same directory.

**Using `go run`:**
```sh
go run .
```

**Using the compiled binary:**
```sh
./git-bundle-backup
```

To specify a different config file path, use the `-config` flag:
```sh
go run . -config="/path/to/your/config.yml"

# Or with the binary:
./git-bundle-backup -config="/path/to/your/config.yml"
```
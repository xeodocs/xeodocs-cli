# XeoDocs CLI

The XeoDocs CLI is a command-line tool designed for translators to interact with the XeoDocs translation system. It simplifies the workflow by handling synchronization with the repository, fetching translation tasks, and submitting completed work.

## Installation

### Prerequisites
- Go 1.21 or higher
- Git installed and configured

### Build from source
```bash
git clone https://github.com/xeodocs/xeodocs-cli.git
cd xeodocs-cli
go build -o xeodocs
```

## Configuration

The CLI uses a `.env` file for configuration (optional in production). Copy the example file:

```bash
cp .env.example .env
```

Edit `.env` and set the following variable:
- `ENVIRONMENT`: `development` (default is `production` if not set)

> **Note:** The `API_URL` is configured automatically based on the environment.
> **Note:** The `API_KEY` is configured automatically via `xeodocs login` and stored in `~/.xeodocs-cli/config.yaml`.
> **Note:** The Project and Language context is automatically detected from the git repository and branch name.

## Usage

### Authentication
Authenticate with the XeoDocs API using your API Key:
```bash
./xeodocs login
# You will be prompted to enter your API Key securely.
```

### Clone
Clone a project repository:
```bash
./xeodocs clone
```
This command will clone the project repository into a directory named after the project slug.

### Sync
Synchronize your local environment with the upstream repository:
```bash
./xeodocs sync
```
This command pulls the latest changes from the main branch and merges them into your current language branch.

### Check Status
View the current status of the translation project:
```bash
./xeodocs status
```
Shows pending files, outdated files, and overall progress.

### List Files
List all files requiring attention (pending or outdated):
```bash
./xeodocs list
```

### Start Translating
Get the next file to translate:
```bash
./xeodocs next
```
This command:
1. Fetches the highest priority file needing translation.
2. Generates a context-aware prompt for your AI assistant.
3. Copies the prompt to your clipboard.

Paste the prompt into Windsurf or Cursor to generate the translation.

### Submit Work
Submit your completed translations:
```bash
./xeodocs submit
```
This command:
1. Commits your changes to the local git branch.
2. Pushes the branch to the remote repository.
3. Notifies the XeoDocs API to update file statuses.

## License
MIT

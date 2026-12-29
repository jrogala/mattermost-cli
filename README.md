# mattermost-cli

CLI for Mattermost team chat interaction.

## Install

Download a binary from the [latest release](https://github.com/jrogala/mattermost-cli/releases/latest), or install with Go:

```bash
go install github.com/jrogala/mattermost-cli@latest
```

## Setup

Set env vars or use login command:

```bash
export MATTERMOST_URL=https://mattermost.example.com
export MATTERMOST_TOKEN=your-access-token
```

Or authenticate interactively:

```bash
mattermost login
```

## Commands

| Command | Description |
|---|---|
| `login` | Authenticate with Mattermost server |
| `me` | Show current user info |
| `latest` | Show latest messages across channels |
| `unread` | Show unread messages |
| `mentions` | Show recent mentions |
| `channel find` | Find a channel by name |
| `channel list` | List joined channels (`--active-since 12h`: only those with a recent post) |
| `channel read` | Read messages from a channel |
| `channel thread` | Read the whole thread that holds a message |
| `channel send` | Send a message to a channel |

## Examples

```bash
$ mattermost-cli unread
UNREAD  MENTIONS  CHANNEL
5       2         general
3       0         dev-team

$ mattermost-cli latest
--- general ---
  Mar 24 10:15  john   Meeting at 2pm in the conference room
  Mar 24 10:10  sarah  Can anyone review the new design mockup?

--- dev-team ---
  Mar 24 14:22  alice  Deployed v1.2.3 to production

$ mattermost-cli channel list
ID                          TYPE     NAME
5dkc57v8yj9xrp2cmy000001   public   general
6dkc57v8yj9xrp2cmy000002   private  dev-team

$ mattermost-cli channel send dev-team "Deployment complete"
Message sent to 6dkc57v8yj9xrp2cmy000002
```

## JSON Output

All commands support `--json` for machine-readable output.

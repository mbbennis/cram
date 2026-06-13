# cram

A small terminal app for memorizing credentials by repetition. Define a list of
secrets in a YAML file, point `cram` at it, and type each one until you've
drilled them into muscle memory.

![cram in action](docs/screenshot.png)

## Install

```sh
go install github.com/mbbennis/cram/cmd/cram@latest
```

## Quickstart

Create `cram.yaml` in your working directory:

```yaml
defaults:
  iterations: 2
  attempts: 3
  shuffle: true

secrets:
  - name: Service Account Password
    source: env
    value: SERVICE_ACCOUNT_PASSWORD

  - name: SSH key passphrase
    source: keyring
    value: ssh-key
```

Then run:

```sh
cram
```

## Sources

Each secret's `value:` is a reference; the `source:` decides how it's resolved.

| Source    | `value:` is...                                                         |
| --------- | ---------------------------------------------------------------------- |
| `env`     | An environment variable name.                                          |
| `keyring` | An OS keychain account (`account` uses service `cram`, or `svc/acct`). |

## Flags

| Flag                  | Effect                                          |
| --------------------- | ----------------------------------------------- |
| `--config PATH`       | Config file (default `./cram.yaml`).            |
| `-i, --iterations N`  | How many times the deck repeats this session.   |
| `-a, --attempts N`    | Cap per-secret attempts (`0` = unlimited).      |
| `--shuffle`           | Shuffle the deck per iteration.                 |
| `--no-shuffle`        | Keep the deck in YAML order.                    |

## Secret options

| Field    | Required | Default | Notes                                                 |
| -------- | -------- | ------- | ----------------------------------------------------- |
| `name`   | yes      |         | Shown at the top of the drill card.                   |
| `source` | yes      |         | One of `env`, `keyring`.                              |
| `value`  | yes      |         | Reference passed to the source.                       |
| `mask`   | no       | `true`  | If `true`, hide what you type. Set `false` to reveal. |

`defaults:` accepts `iterations`, `attempts`, `shuffle`, and `mask` — each one
acts as the default for the corresponding secret/CLI setting.

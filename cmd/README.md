# Example commands

The executables in this directory are practical examples of the public packages
and protocol implementation. They are intended for local diagnostics and as
starting points for custom clients.

## Building

From the repository root:

```sh
make
```

This writes the executables to `bin/`. Build or run one command directly with Go,
for example:

```sh
go run ./cmd/observer -example
go run ./cmd/manager -config=/path/to/easysmarter.json
```

## Shared configuration flags

The `manager` and `observer` commands use the shared runner in this directory:

| Flag | Meaning |
| --- | --- |
| `-config <path>` | Load a JSON configuration file. |
| `-example` | Print an example configuration and exit. |
| `-sep <value>` | Write the supplied separator between observer JSON messages. The default is CR + form feed. |

Run `-example`, remove its comments, and replace the placeholder keys and
credentials before using the file. Do not commit real keys, credentials, or a
production configuration.

`forwarder` and `keydump` are standalone diagnostics and have their own flags.

## Examples

- [manager](manager/README.md): discovery, property reads, configuration export,
  and cable tests.
- [observer](observer/README.md): passive decoding of traffic.
- [keydump](keydump/README.md): extraction of keys from firmware images.
- [forwarder](forwarder/README.md): one-way UDP forwarding.

These programs access the local network and some operations can change or reboot
switches when adapted. Review a command's behavior before running it against
production equipment.

# go-easysmarter

Go utilities for discovering, observing, and managing TP-Link Easy Smart
switches over the vendor TLV/UDP protocol.

## Commands

Build all commands:

```sh
make
```

| Command | Purpose |
| --- | --- |
| [`observer`](cmd/observer/README.md) | Passively decode and print protocol traffic. |
| [`manager`](cmd/manager/README.md) | Discover switches and demonstrate property reads and write operations. |
| [`keydump`](cmd/keydump/README.md) | Extract protocol keys from supported firmware resources. |
| [`forwarder`](cmd/forwarder/README.md) | Forward captured UDP traffic to another IPv4 host. |

See the [command guide](cmd/README.md) for shared options and executable-specific
details.

Run a command with a configuration file:

```sh
go run ./cmd/manager -config=/path/to/easysmarter.json
```

Print an example configuration:

```sh
go run ./cmd/manager -example
```

## Configuration

The example configuration documents the required network interface, protocol
RC4/RSA keys, and switch credentials. Credentials can be specified per switch
MAC address, with `Default` used as a fallback. Credential entries use
`Username` and `Password`; the legacy `User` and `Pass` names are not supported.

Use the keys extracted from your own TP-Link client installation. Keys and
credentials must not be committed to the repository.

The network implementation currently targets Linux and binds each UDP socket to
the configured interface.

The `RSA` configuration uses the protocol's 64-bit key format. `Modulus`,
`PublicExponent`, and `PrivateExponent` must be positive integers, and the
modulus must fit in 64 bits. Invalid or incomplete RSA configuration is
rejected while processing encryption or decryption rather than causing a
protocol message to be processed with an unusable key.

## Development

```sh
make test
make check
```

The protocol implementation is under `internal/`. Public configuration,
manager/property, and observer/decoder APIs are under `pkg/`; see the
[package guide](pkg/README.md) for a library usage overview.

## Protocol notes

- The client limits traffic to one message per second per switch.
- POST operations establish a session/token once and reuse it.
- Some switch models require the RSA-negotiated RC4 key; others continue to use
  the default protocol key.
- RSA challenge TLV 528 values contain four 16-bit little-endian ciphertext
  limbs. The `00 04` prefix is the big-endian limb count, not part of the
  ciphertext. Nil, negative, or larger-than-64-bit values are rejected instead
  of being truncated during encoding.
- A switch may not reply when the cable-test target is the port carrying the
  request.

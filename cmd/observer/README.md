# Observer example

`observer` passively listens for Easy Smart management traffic on UDP ports
29808 and 29809. It decodes each packet into its protocol header and typed TLVs,
then writes the result as formatted JSON.

## Run

```sh
go run ./cmd/observer -config=/path/to/easysmarter.json
```

To generate a configuration template:

```sh
go run ./cmd/observer -example
```

The observer does not need switch credentials, but it needs the protocol RC4 and
RSA keys to decode protected traffic. When it sees an RSA session-key challenge,
it decrypts the challenge and uses the negotiated key for subsequent messages
from that switch.

Wire values are converted to named, JSON-friendly values by the public
`pkg/observer` decoder, so the same behavior is available to applications that
do not use this example command.

## Output and separators

Each decoded datagram includes the source IPv4 address, source port, destination
port, header, and content. By default, records are separated with carriage return
plus form feed:

```sh
go run ./cmd/observer -config=easysmarter.json -sep=$'\n---\n'
```

Cancel the process with `Ctrl+C`. Known malformed RSA challenges or decode
errors stop the observer and are reported by the shared command runner.

# Manager example

`manager` demonstrates how to use `pkg/manager` to discover Easy Smart switches
and read their properties.

## Run

From the repository root:

```sh
go run ./cmd/manager -example > easysmarter.json
# Edit easysmarter.json to provide real interface, keys, and credentials.
go run ./cmd/manager -config=easysmarter.json
```

The program:

1. binds to the configured network interface;
2. discovers switches for five seconds;
3. prints the discovered-switch records;
4. reads the system, port, VLAN, QoS, IGMP, and related properties;
5. reads the binary switch configuration;
6. starts a cable test on each discovered port.

Results and per-operation errors are written to standard output as JSON and
human-readable messages.

## Safety and model differences

This is an example rather than a read-only inventory command: cable testing is a
POST operation and requires valid credentials. A switch may not answer while
the tested port is the port carrying the management request. Unsupported
properties also report errors; those errors do not prevent the example from
continuing with the remaining properties and switches.

The typed property requests can be reused independently in an application. See
the [package guide](../../pkg/README.md).

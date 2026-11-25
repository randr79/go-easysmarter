# Public packages

The `pkg/` tree provides configuration, observation, switch management, and
typed property models. The code under `internal/` is protocol machinery and is
not part of the public API.

## Configuration

`pkg.Config` holds the bound network interface, per-switch credentials, the
default RC4 key, and the 64-bit RSA key. JSON configuration used by the example
commands is decoded directly into this type.

Credentials can be keyed by the switch MAC address. `Default` is used when no
MAC-specific entry exists. Each entry must use `Username` and `Password`; the
legacy `User` and `Pass` names are not supported. MAC matching uses the
lower-case, colon-separated form produced by the library.

## Manager

Create a manager, start its listener, then discover and query switches:

```go
mgr, err := manager.NewManager(cfg, 0)
if err != nil {
    return err
}
if err := mgr.Run(ctx); err != nil {
    return err
}

switches, err := mgr.Discover(ctx, 5*time.Second)
if err != nil {
    return err
}

for _, discovered := range switches {
    info, err := manager.Read[properties.SystemInfo](
        ctx,
        discovered.Switch,
        mgr,
    )
    // Handle discovery and read errors before using info.
}
```

A zero request timeout selects the manager default. A context with a deadline
can be used to bound the lifetime of callers.

Use `manager.Read` for property requests and `manager.Write` for POST operations.
Write operations establish and reuse a session, require credentials, and may
alter switch state.

## Observer

`observer.NewObserver` accepts a message callback:

```go
obs := observer.NewObserver(cfg, func(
    msg observer.TlvMessage,
    source netip.AddrPort,
    destinationPort uint16,
) error {
    decoded, err := msg.Decode()
    if err != nil {
        return err
    }
    // Record, render, or forward decoded.
    return nil
})

if err := obs.Observe(ctx); err != nil {
    return err
}
```

The observer listens on the switch and manager UDP ports and supplies protocol
messages to the callback. `TlvMessage.Decode`, or the package-level
`observer.DecodeTLVs`, converts their TLVs into named, JSON-friendly values. The
observer tracks negotiated per-switch session keys while the process is running.

## Property models

`pkg/manager/properties` contains typed models for system information, ports,
IGMP, VLANs, QoS, monitoring, configuration transfer, and operations. See the
[manager command](../cmd/manager/README.md) for a complete discovery-and-read
example.

The package currently uses Linux's interface binding implementation. Inspect a
switch's capabilities before issuing typed operations; firmware support differs
between models.

# Keydump example

`keydump` extracts the protocol RC4 and 64-bit RSA key material embedded in
supported TP-Link Easy Smart firmware images.

## Usage

```sh
go build -o keydump ./cmd/keydump

# From the repository root, download either a binary or a ZIP over HTTP(S).
./keydump -url "https://example.com/firmware.zip"

# Read a local binary file.
./keydump -file "/path/to/firmware.bin"
```

Provide exactly one of `-url` or `-file`. A downloaded URL ending in `.zip` is
expanded and its `.bin` members are searched. Local ZIP files are not expanded;
extract their binary first.

## Output Format

The command writes JSON with the RC4 key as an ASCII string and the RSA64
parameters as decimal integers:

```json
{
    "RC4": "[ASCII string starting with Ei2HNryt]",
    "RSA": {
        "Modulus": 10000000000000000001,
        "PublicExponent": 65537,
        "PrivateExponent": 10000000000000000007
    }
}
```

## Key Extraction
The tool locates:

- a 256-byte RC4 key beginning with the firmware signature `Ei2HNryt`;
- an RSA key tuple consisting of a modulus, public exponent, and private
  exponent.

## Known Limitations

1. Firmware download URLs can become unavailable.
2. Extraction has only been tested with a small number of firmware versions
   from 2023-2025.
3. RSA key negotiation appeared in newer firmware. The input must contain it;
   older images may only contain the RC4 key.
4. Only the protocol's 64-bit RSA format is supported.

Extracted values are sensitive protocol material. Keep the resulting
configuration private and out of version control.

## Tested Firmware

| Model | Version | Date | Status |
|-------|---------|------|--------|
| TL-SG105E | V5.0 | 2025-07-10 | Works |
| SG105E | V5.0 | 2023-02-14 | Works |
| SG108E | V6.0 | 2025-07-10 | Works |

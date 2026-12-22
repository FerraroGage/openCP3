# DC360 Pro screen protocol

Tested on a DC360 Pro ARGB Display, hardware V2.0, firmware V1.2.3, app V1.0.2.

- 2.4 inch, 240 x 320, portrait. USB serial device `VID_1D6B&PID_0112`, opened at 115200 8N1 with DTR and RTS on.

## Messages

```
5A | esc( length:u16be | payload | checksum:u8 ) | 5A
```

- `length` is the payload length + 5. `checksum` is the low byte of the sum of `length` and `payload`. Both are worked out before escaping.
- Escaping: `5B` becomes `5B 02`, `5A` becomes `5B 01`.
- The payload is text that looks like HTTP:

```
POST conn 1\r\n
SeqNumber=0\r\n
Date=<unix ms>\r\n
\r\n
```

With a body, add `ContentType=json` and `ContentLength=n`. Replies start with `1 200` or `1 400` and carry `AckNumber`, which is the request's `SeqNumber` + 1.

## Startup

| Command | Body |
|---|---|
| `conn` | none. The reply describes the device |
| `power` | `{"event":"resume"}` |
| `timeout` | `{"value":60}` |

Also seen: `brightness` `{"value":0-100}` and `rotate` `{"degree":0 or 180}`.

## Sending a picture

1. `transport` with `{"type":"media","fileSize":N,"fileName":"2026-01-31_12-00-00-000.osd"}`. Wait for `1 200`.
2. Write the file's bytes as they are, in pieces of up to 1000. No markers, escaping, header or checksum. After the last byte the cooler replies once with `AckNumber=0`.
3. `transported` with `{"md5":"todo","fileName":"..."}`.

The `.osd` file is a 240 x 320 RGBA PNG. Use a new file name every time: a name the cooler already has is answered with `1 400`.

If anything extra is mixed into the bytes in step 2, the cooler still answers `200` but shows a white screen.

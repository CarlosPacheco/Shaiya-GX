# Protocol: Login and world handshakes

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0xA101`](#opcode-a101) | LoginHandshake |
| [`0xA102`](#opcode-a102) | LoginRequest |
| [`0xA106`](#opcode-a106) | LoginRequestEx |
| [`0xA201`](#opcode-a201) | ServerList |
| [`0xA202`](#opcode-a202) | SelectServer |
| [`0xA301`](#opcode-a301) | GameHandshake |
| [`0xA303`](#opcode-a303) | Ping |

## Opcode a101

**`0xA101` — LoginHandshake**

Starts login negotiation and exchanges the handshake fields used to establish login encryption.

Declarations: [packet.LoginHandshake](../../server/internal/packet/packet.go#L211), [proto.LoginHandshake](../../internal/proto/opcodes.go#L197).

**C→S receive adapters:** [frame (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L200)

**S→C serializers:** [handshake (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L103)

**Client receive paths:** [authenticate (internal/session/session.go)](../../internal/session/session.go#L83)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handshake — server/cmd/gx_login/main.go</summary>

[Source definition](../../server/cmd/gx_login/main.go#L103)

**Field operations in source order** — `w.U8(0)` → `w.U8(uint8(len(exponent)))` → `w.U8(uint8(len(modulus)))` → `w.Bytes(exponent[:])` → `w.Bytes(modulus[:])`.

```go
func handshake() []byte {
	exponent, modulus := crypto.LoginPublicKey()
	w := packet.New(packet.LoginHandshake)
	w.U8(0)
	w.U8(uint8(len(exponent)))
	w.U8(uint8(len(modulus)))
	w.Bytes(exponent[:])
	w.Bytes(modulus[:])
	return w.MustFinish()
}
```

</details>

<details><summary>KeyReply — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L27)

**Field operations in source order** — `w.U8(128)` → `w.Raw(block)`.

```go
func KeyReply(block []byte) ([]byte, error) {
	if len(block) != 128 {
		return nil, fmt.Errorf("proto: RSA block is %d bytes, the client sends 128", len(block))
	}
	w := NewWriter(LoginHandshake)
	w.U8(128)
	w.Raw(block)
	return w.Bytes(), nil
}
```

</details>

<details><summary>DecodeLoginHello — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L16)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Bytes(el)` → `r.Bytes(ml)`.

```go
func DecodeLoginHello(p []byte) (m LoginHello, err error) {
	r := NewReader(p)
	m.Unk = r.U8()
	el, ml := int(r.U8()), int(r.U8())
	m.ExponentLE = r.Bytes(el)
	m.ModulusLE = r.Bytes(ml)
	return m, r.Err()
}
```

```go
type LoginHello struct {
	Unk        uint8
	ExponentLE []byte
	ModulusLE  []byte
}
```

</details>

## Opcode a102

**`0xA102` — LoginRequest**

Authenticates the account via the fixed-width credential route. The request carries a 32-byte username and 16-byte password field. The same response opcode also answers the GX credential envelope.

Declarations: [packet.LoginRequest](../../server/internal/packet/packet.go#L212), [proto.LoginRequest](../../internal/proto/opcodes.go#L198).

**C→S receive adapters:** [frame (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L226)

**S→C serializers:** [loginReply (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L114)

**Client receive paths:** [authenticate (internal/session/session.go)](../../internal/session/session.go#L83)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>loginReply — server/cmd/gx_login/main.go</summary>

[Source definition](../../server/cmd/gx_login/main.go#L114)

**Field operations in source order** — `w.U8(result)` → `w.U32(userUID)` → `w.U8(permission)` → `w.Bytes(identity[:])`.

```go
func loginReply(result uint8, userUID uint32, permission uint8, identity [16]byte) []byte {
	w := packet.New(packet.LoginRequest)
	w.U8(result)
	if result == 0 {
		w.U32(userUID)
		w.U8(permission)
		w.Bytes(identity[:])
	}
	return w.MustFinish()
}
```

</details>

<details><summary>LoginRequestPacket — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L39)

**Field operations in source order** — `w.Fixed(user, 32, true)` → `w.Fixed(password, 16, false)`.

```go
func LoginRequestPacket(user, password string) []byte {
	w := NewWriter(LoginRequest)
	w.Fixed(user, 32, true)
	w.Fixed(password, 16, false)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeLoginResult — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L54)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()` → `r.Bytes(16)`.

```go
func DecodeLoginResult(p []byte) (m LoginResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	if m.Result == 0 {
		m.UserUID = r.U32()
		m.Permission = r.U8()
		copy(m.Token[:], r.Bytes(16))
	}
	return m, r.Err()
}
```

```go
type LoginResult struct {
	Result     uint8 // 0 = ok
	UserUID    uint32
	Permission uint8
	Token      [16]byte
}
```

</details>

### Dispatch and client processing

<details><summary>frame — server/cmd/gx_login/main.go:226</summary>

[Source branch](../../server/cmd/gx_login/main.go#L226)

```go
case packet.LoginRequest, packet.Opcode(authwire.Opcode):
		var username, secret string
		if packet.Opcode(opcode) == packet.LoginRequest {
			if len(payload) < 50 {
				return fmt.Errorf("short login request")
			}
			username = packet.FixedText(payload[2:34])
			secret = packet.FixedText(payload[34:50])
			if err := authwire.Validate(username, secret); err != nil {
				return err
			}
		} else {
			var err error
			username, secret, err = authwire.Decode(payload)
			if err != nil {
				return err
			}
		}
		if !loginByIP.Allow(remote) || !loginByAccount.Allow(strings.ToLower(username)) {
			if err := c.write(loginReply(authwire.ResultRateLimited, 0, 11, [16]byte{}), "0xA102 login failed"); err != nil {
				return err
			}
			return fmt.Errorf("login rate exceeded")
		}
		password := secret // never logged
		c.log.Printf("GX Server Login request username=%q", username)
		c.sessionID = session.NewSessionID()
		login, err := db.TryGameLogin(username, password, c.sessionID, remote)
		if err != nil {
			c.log.Printf("GX Server Login database error: %v", err)
			return c.write(loginReply(authwire.ResultStorageError, 0, 11, [16]byte{}), "0xA102 login failed")
		}
		result, permission := db.LoginDecision(login)
		if login.Status == -1 {
			result = 1
		} // same public failure as an unknown account
		// The password matched: a block state without its own code is still a block.
		if login.Status >= 3 && login.Status <= 5 {
			result = 4
		}
		if result != 0 {
			c.log.Printf("GX Server Login rejected username=%q status=%d result=%d", username, login.Status, result)
			return c.write(loginReply(result, 0, permission, [16]byte{}), "0xA102 login failed")
		}
		c.userUID = uint32(login.UserUID)
		c.log.SetTag(c.log.Tag() + "/" + username)
		identity := session.NewIdentity()
		if err := session.Save(session.Handoff{Identity: identity, AESMaterial: c.material,
			UserUID: c.userUID, SessionID: c.sessionID, CredentialVersion: login.CredentialVersion}); err != nil {
			return err
		}
		c.log.Printf("GX Server Login authenticated user_uid=%d permission=%d", c.userUID, permission)
		if err := c.write(loginReply(0, c.userUID, permission, identity), "0xA102 login success"); err != nil {
			return err
		}
		return c.write(serverList(), "0xA201 server list")
```

</details>

## Opcode a106

**`0xA106` — LoginRequestEx**

Declares the legacy extended login request with a 33-byte password field. The current GX client uses its normal or GX credential route.

Declarations: [proto.LoginRequestEx](../../internal/proto/opcodes.go#L230).

Source notes: Opcodes not named in Rapture's catalog. 0x5992f0 with its flag set: 33-byte password

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.

## Opcode a201

**`0xA201` — ServerList**

Sends the available world servers after successful login.

Declarations: [packet.ServerList](../../server/internal/packet/packet.go#L213), [proto.ServerList](../../internal/proto/opcodes.go#L199).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [serverList (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L125)

**Client receive paths:** [authenticate (internal/session/session.go)](../../internal/session/session.go#L83)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>serverList — server/cmd/gx_login/main.go</summary>

[Source definition](../../server/cmd/gx_login/main.go#L125)

**Field operations in source order** — `w.U8(1)` → `w.U8(1)` → `w.U8(0)` → `w.U16(0)` → `w.U16(100)` → `w.FixedString("GX Server", 32)`.

```go
func serverList() []byte {
	w := packet.New(packet.ServerList)
	w.U8(1)    // server count
	w.U8(1)    // server id
	w.U8(0)    // status
	w.U16(0)   // users
	w.U16(100) // capacity
	w.FixedString("GX Server", 32)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeServerList — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L74)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.Fixed(32)`.

```go
func DecodeServerList(p []byte) ([]Server, error) {
	r := NewReader(p)
	n := int(r.U8())
	out := make([]Server, 0, n)
	for i := 0; i < n && r.Err() == nil; i++ {
		out = append(out, Server{ID: r.U8(), Status: r.U8(), Users: r.U16(), Capacity: r.U16(), Name: r.Fixed(32)})
	}
	return out, r.Err()
}
```

```go
type Server struct {
	ID       uint8
	Status   uint8
	Users    uint16
	Capacity uint16
	Name     string
}
```

</details>

## Opcode a202

**`0xA202` — SelectServer**

Selects a world by server ID and client revision. On success the reply contains the status and IPv4 address. The earlier [0xA102](protocol-authentication.md#opcode-a102) reply already supplied the handoff token.

Declarations: [packet.SelectServer](../../server/internal/packet/packet.go#L214), [proto.SelectServer](../../internal/proto/opcodes.go#L200).

**C→S receive adapters:** [frame (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L282)

**S→C serializers:** [selectServerReply (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L136)

**Client receive paths:** [SelectServer (internal/session/session.go)](../../internal/session/session.go#L138)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>selectServerReply — server/cmd/gx_login/main.go</summary>

[Source definition](../../server/cmd/gx_login/main.go#L136)

**Field operations in source order** — `w.U8(status)` → `w.Bytes(ip)`.

```go
func selectServerReply(status uint8) []byte {
	w := packet.New(packet.SelectServer)
	w.U8(status)
	ip := net.ParseIP(config.PublicIP()).To4()
	if ip == nil {
		ip = net.IPv4(127, 0, 0, 1).To4()
	}
	w.Bytes(ip)
	return w.MustFinish()
}
```

</details>

<details><summary>SelectServerPacket — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L88)

**Field operations in source order** — `w.U8(serverID)` → `w.U32(version)`.

```go
func SelectServerPacket(serverID uint8, version uint32) []byte {
	w := NewWriter(SelectServer)
	w.U8(serverID)
	w.U32(version)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeSelectServer — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L101)

**Field operations in source order** — `r.U8()` → `r.Bytes(4)`.

```go
func DecodeSelectServer(p []byte) (m SelectServerResult, err error) {
	r := NewReader(p)
	m.Status = r.U8()
	copy(m.IPv4[:], r.Bytes(4))
	return m, r.Err()
}
```

```go
type SelectServerResult struct {
	Status uint8
	IPv4   [4]byte
}
```

</details>

### Dispatch and client processing

<details><summary>frame — server/cmd/gx_login/main.go:282</summary>

[Source branch](../../server/cmd/gx_login/main.go#L282)

```go
case packet.SelectServer:
		if len(payload) < 7 || c.userUID == 0 {
			return nil
		}
		version, _ := packet.U32(payload[3:7])
		c.log.Printf("GX Server Login select server world_id=%d client_version=%d", payload[2], version)
		status := uint8(0)
		if version != itemstack.ClientVersion {
			status = 1
		}
		return c.write(selectServerReply(status), "0xA202 select server")
```

</details>

## Opcode a301

**`0xA301` — GameHandshake**

Presents the login handoff to the world server and negotiates the world session state.

Declarations: [packet.GameHandshake](../../server/internal/packet/packet.go#L215), [proto.GameHandshake](../../internal/proto/opcodes.go#L201).

**C→S receive adapters:** [frame (server/internal/world/session.go)](../../server/internal/world/session.go#L657)

**S→C serializers:** [buildWorldHandshake (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L16)

**Client receive paths:** [DialWorldContext (internal/session/session.go)](../../internal/session/session.go#L165)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildWorldHandshake — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L16)

**Field operations in source order** — `w.U8(0)` → `w.U8(2)` → `w.Bytes([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16})`.

```go
func buildWorldHandshake() []byte {
	w := packet.New(packet.GameHandshake)
	w.U8(0)
	w.U8(2)
	w.Bytes([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16})
	return w.MustFinish()
}
```

</details>

<details><summary>WorldHelloPacket — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L110)

**Field operations in source order** — `w.U32(userUID)` → `w.Raw(token[:])`.

```go
func WorldHelloPacket(userUID uint32, token [16]byte) []byte {
	w := NewWriter(GameHandshake)
	w.U32(userUID)
	w.Raw(token[:])
	return w.Bytes()
}
```

</details>

<details><summary>DecodeWorldHandshake — internal/proto/login.go</summary>

[Source definition](../../internal/proto/login.go#L125)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.Bytes(16)`.

```go
func DecodeWorldHandshake(p []byte) (m WorldHandshake, err error) {
	r := NewReader(p)
	m.Status = r.U8()
	m.Mode = r.U8()
	copy(m.Seed[:], r.Bytes(16))
	return m, r.Err()
}
```

```go
type WorldHandshake struct {
	Status uint8
	Mode   uint8
	Seed   [16]byte
}
```

</details>

## Opcode a303

**`0xA303` — Ping**

Requests a world keepalive. The world answers with opcode [0xA303](protocol-authentication.md#opcode-a303) and a zero uint16 body.

Declarations: [packet.Ping](../../server/internal/packet/packet.go#L216), [proto.Ping](../../internal/proto/opcodes.go#L202).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L309)

**S→C serializers:** [buildPing (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L109)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildPing — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L109)

**Field operations in source order** — `w.U16(0)`.

```go
func buildPing() []byte {
	w := packet.New(packet.Ping)
	w.U16(0)
	return w.MustFinish()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:309</summary>

[Source branch](../../server/internal/world/dispatch.go#L309)

```go
case packet.Ping:
		s.send(buildPing(), "0xA303 ping")
```

</details>

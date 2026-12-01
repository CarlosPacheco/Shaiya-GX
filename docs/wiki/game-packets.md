# Game packets

> Generated from Go source by `tools/generate_server_reference.py`; do not edit by hand.

This reference covers **336 GX opcodes** in **15 families**, from login through live world traffic.
Each entry describes the packet’s purpose in GX and links the code for its payload, processing and client behavior. The same numeric opcode can have separate request and response bodies or different meanings in different session phases.

- [Complete numeric index](server-opcodes.md) for lookup by hexadecimal opcode or source name.
- [Wire conventions and session phases](server-protocol.md) for framing, byte order, encryption boundaries and stack-width rules.
- [Shared codec appendix](server-codecs.md) for nested records and shared readers.

## Packet families

| Family | Opcodes |
|---|---:|
| [Characters and account selection](protocol-characters.md) | 13 |
| [Character actions and transport](protocol-actions.md) | 28 |
| [Targets, ground objects and world time](protocol-targets.md) | 12 |
| [Combat, skills and character resources](protocol-combat.md) | 39 |
| [Monsters and NPCs](protocol-mobs.md) | 18 |
| [Shops, storage and blacksmith](protocol-services.md) | 12 |
| [Quest lifecycle](protocol-quests.md) | 8 |
| [Player exchange and personal markets](protocol-trade.md) | 24 |
| [Party, raid and group resources](protocol-groups.md) | 34 |
| [Guilds and guild storage](protocol-guilds.md) | 35 |
| [Chat and legacy administration](protocol-chat.md) | 16 |
| [Relics, friends and PvP rewards](protocol-social.md) | 37 |
| [Item Mall and account points](protocol-mall.md) | 6 |
| [GX protocol extensions](protocol-extensions.md) | 47 |
| [Login and world handshakes](protocol-authentication.md) | 7 |

## Reading an entry

The purpose describes how GX uses the opcode. The endpoint links distinguish request handling, server emission and client processing. Payload excerpts retain branches, repeated rows and delegated parsing. The ordered wire operations provide a quick scan of field names and primitive widths where the source supplies them.

A declared legacy opcode can have no GX endpoint. In that case the entry identifies the declaration and any available compatibility evidence. Consult the linked source for dynamically selected response opcodes and variants.

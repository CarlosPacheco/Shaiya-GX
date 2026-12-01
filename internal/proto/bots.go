package proto

// BotIDBase starts the IDs of the GM test bots (/bots). The bots are not
// grounded by the server, which holds no map geometry; clients use the range
// to place them on their own floor.
const BotIDBase uint32 = 0x60000000

// IsBotID reports whether a player ID belongs to a GM test bot.
func IsBotID(id uint32) bool { return id > BotIDBase && id < BotIDBase+0x10000000 }

-- Pets and costumes: yellow item name (ReqDex 4), +5 in the six main stats, no requirements.
UPDATE PS_GameDefs_Items SET ReqDex = 4, ConstStr = 5, ConstDex = 5, ConstRec = 5, ConstInt = 5, ConstWis = 5, ConstLuc = 5 WHERE Type IN (120, 150);
UPDATE PS_GameDefs_Items SET ReqStr = 0, ReqRec = 0, ReqInt = 0, ReqWis = 0, Reqluc = 0 WHERE Type = 120;

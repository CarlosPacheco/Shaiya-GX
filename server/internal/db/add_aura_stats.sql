-- Every aura gives +5 to the six stats, like the wings.
UPDATE PS_GameDefs_Items SET ConstStr=5, ConstDex=5, ConstRec=5, ConstInt=5, ConstWis=5, ConstLuc=5
WHERE ItemID BETWEEN 125001 AND 125009;

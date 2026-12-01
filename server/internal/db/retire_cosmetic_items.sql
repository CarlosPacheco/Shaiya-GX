-- Retire the old equipment families and all bundles that could grant them.
DELETE FROM PS_GameDefs_ProductList
WHERE 120 IN (ItemID1/1000, ItemID2/1000, ItemID3/1000, ItemID4/1000, ItemID5/1000, ItemID6/1000,
              ItemID7/1000, ItemID8/1000, ItemID9/1000, ItemID10/1000, ItemID11/1000, ItemID12/1000,
              ItemID13/1000, ItemID14/1000, ItemID15/1000, ItemID16/1000, ItemID17/1000, ItemID18/1000,
              ItemID19/1000, ItemID20/1000, ItemID21/1000, ItemID22/1000, ItemID23/1000, ItemID24/1000)
   OR 150 IN (ItemID1/1000, ItemID2/1000, ItemID3/1000, ItemID4/1000, ItemID5/1000, ItemID6/1000,
              ItemID7/1000, ItemID8/1000, ItemID9/1000, ItemID10/1000, ItemID11/1000, ItemID12/1000,
              ItemID13/1000, ItemID14/1000, ItemID15/1000, ItemID16/1000, ItemID17/1000, ItemID18/1000,
              ItemID19/1000, ItemID20/1000, ItemID21/1000, ItemID22/1000, ItemID23/1000, ItemID24/1000);

DELETE FROM PS_GameDefs_BaseItemsDefs WHERE Type IN (120,150);
DELETE FROM PS_GameDefs_Items WHERE Type IN (120,150);
UPDATE PS_GameData_CharItems SET Del=1 WHERE Del=0 AND Type IN (120,150);
DELETE FROM PS_GameData_UserStoredItems WHERE Type IN (120,150);
DELETE FROM PS_GameData_GuildStoredItems WHERE Type IN (120,150);
DELETE FROM PS_GameData_UserStoredPointItems WHERE ItemID/1000 IN (120,150);

-- Preserve gold on active listings and account history for completed sales.
INSERT INTO GX_AuctionClaims(Auction,Owner,Gold,Reason,Ends)
SELECT ID,Seller,Deposit,'Canceled',unixepoch()+14*86400 FROM GX_Auctions
WHERE State='active' AND ItemType IN (120,150);
INSERT INTO GX_AuctionClaims(Auction,Owner,Gold,Reason,Ends)
SELECT ID,Bidder,Price,'Refund',unixepoch()+14*86400 FROM GX_Auctions
WHERE State='active' AND Bidder<>0 AND ItemType IN (120,150);
UPDATE GX_Auctions SET State='Canceled',Version=Version+1 WHERE State='active' AND ItemType IN (120,150);
UPDATE GX_AuctionClaims SET Claimed=1 WHERE Gold=0 AND Claimed=0
  AND Auction IN (SELECT ID FROM GX_Auctions WHERE ItemType IN (120,150));

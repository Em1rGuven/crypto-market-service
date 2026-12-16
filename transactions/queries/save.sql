INSERT INTO assets (userid, cryptid, amount)
VALUES ($1, $2, $3)
ON CONFLICT (userid, cryptid) 
DO UPDATE SET 
amount = assets.amount + EXCLUDED.amount;
UPDATE assets
SET amount = amount - $1
WHERE userid = $2 AND cryptid = $3
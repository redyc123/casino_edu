CREATE TABLE IF NOT EXISTS rounds(
 id text primary key,owner text not null, game text, choice text,bet bigint,status text,outcome text,payout bigint,reason text,created timestamptz default now(),retry timestamptz default now());
CREATE INDEX IF NOT EXISTS history ON rounds(owner,created desc);
CREATE INDEX IF NOT EXISTS pending ON rounds(retry) WHERE status IN ('DEBIT','CREDIT','REFUND');

CREATE TABLE IF NOT EXISTS accounts(owner text primary key,balance bigint not null check(balance>=0));
CREATE TABLE IF NOT EXISTS operations(
 id text primary key,owner text not null,round_id text,kind text,amount bigint,status text,reason text,created timestamptz default now(),unique(round_id,kind));
CREATE INDEX IF NOT EXISTS transactions ON operations(owner,created desc);

ALTER TABLE users ADD COLUMN ethereum_key_ciphertext text;

ALTER TABLE partners
    ADD COLUMN ethereum_signer_address text,
    ADD COLUMN ethereum_key_ciphertext text;

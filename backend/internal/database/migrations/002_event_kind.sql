-- DEF-04: o histórico passa a registrar também mudanças de valor, não só de status.
-- "status" = mudança de status (pública no link do cliente); "price_change" = interna.
ALTER TABLE order_events
    ADD COLUMN kind text NOT NULL DEFAULT 'status'
    CHECK (kind IN ('status', 'price_change'));

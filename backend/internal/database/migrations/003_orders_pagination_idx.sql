-- DEF-05: a listagem pagina por (created_at, id) dentro da empresa. Este índice atende
-- a lista sem filtro de status, que é a mais usada ("em aberto" e "todas").
CREATE INDEX service_orders_org_created_idx ON service_orders (org_id, created_at DESC, id DESC);

-- =============================================================================
--  SEED · Catálogo de la tienda (5 categorías + 10 productos)
--  Uso: psql -U postgres -d go_store -f seed.sql
-- =============================================================================
SET client_encoding = 'UTF8';

TRUNCATE cart_items, carts, order_items, orders, reviews, products, categories, users, refresh_tokens
RESTART IDENTITY CASCADE;

INSERT INTO categories (name, description) VALUES
  ('Cerámica',    'Piezas de barro y gres hechas a mano'),
  ('Textil',      'Lino, lana y tejidos naturales'),
  ('Iluminación', 'Lámparas y velas de luz cálida'),
  ('Papelería',   'Cuadernos y herramientas de escritura'),
  ('Cocina',      'Utensilios para una mesa considerada');

INSERT INTO products (name, description, price, stock, image_url, category_id) VALUES
  ('Taza de barro negro',
   'Hecha a mano en Oaxaca por la familia Martínez. Cada pieza toma tres semanas en completarse. El barro negro se logra puliendo la arcilla antes de la segunda cocción. Apta para microondas. Capacidad: 240 ml.',
   48, 24, 'https://images.unsplash.com/photo-1514228742587-6b1558fcca3d?w=800&q=75', 1),

  ('Lámpara de mesa Kyoto',
   'Pantalla de papel washi sobre estructura de bambú. Luz cálida, difusa, pensada para lecturas nocturnas. El cable de lino se puede enrutar por dentro de la estructura para un acabado limpio.',
   124, 12, 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=800&q=75', 3),

  ('Mantel de lino crudo',
   'Tejido en telar manual por cooperativa en Galicia. El lino se vuelve más suave con cada lavado. Recomendado para mesas de 4 a 6 personas.',
   86, 10, 'https://images.unsplash.com/photo-1604762524889-3e2fcc145683?w=800&q=75', 2),

  ('Cuaderno cosido a mano',
   'Cien hojas de papel algodón de 120g, cosidas con hilo de algodón encerado. Tapa de cartón forrado en tela. Fabricado en un taller de Buenos Aires.',
   32, 40, 'https://images.unsplash.com/photo-1531346878377-a5be20888e57?w=800&q=75', 4),

  ('Tetera de hierro fundido',
   'Moldeada en arena, acabado mate. La tapa cierra con un silbido suave cuando el agua rompe hervor. Interior esmaltado para evitar sabores metálicos. Incluye infusor de acero inoxidable.',
   158, 8, 'https://images.unsplash.com/photo-1571167530149-c1105da4c2c7?w=800&q=75', 5),

  ('Cojín de lana merina',
   'Tejido en punto grueso con lana merina de pastoreo patagónico. Relleno de kapok, fibra natural más ligera que el algodón. Funda lavable por separado.',
   72, 15, 'https://images.unsplash.com/photo-1584100936595-c0654b55a2e2?w=800&q=75', 2),

  ('Plato hondo esmaltado',
   'Esmalte color hueso sobre gres. El borde irregular es intencional: cada plato es único. Apto para lavavajillas y horno hasta 200°C.',
   38, 30, 'https://images.unsplash.com/photo-1578749556568-bc2c40e68b61?w=800&q=75', 1),

  ('Vela de cera de soja',
   'Mezcla de ceras vegetales con aroma a hinojo y vetiver. Recipiente de vidrio soplado, reutilizable como vaso pequeño. Duración aproximada: 40 horas.',
   28, 50, 'https://images.unsplash.com/photo-1519710164239-da123dc03ef4?w=800&q=75', 3),

  ('Cuchara de olivo',
   'Tallada a mano de una sola pieza de madera de olivo. El aceite natural de la madera protege contra la humedad. Ideal para servir ensaladas o salteados.',
   18, 35, 'https://images.unsplash.com/photo-1590794056226-79ef3a8147e1?w=800&q=75', 5),

  ('Set de plumas fuente',
   'Tres plumas con cuerpo de resina translúcida en tonos diferentes. Plumín de acero alemán. Incluye un frasco de tinta negra de 30 ml. Embalaje en caja de cartón reciclado.',
   64, 20, 'https://images.unsplash.com/photo-1585336261022-680e295ce3fe?w=800&q=75', 4);

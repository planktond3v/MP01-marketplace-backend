-- Seed data (manual path). Mirrors the Go seeders in `seeders/`.
-- Prefer `go run cmd/seeder/main.go` which also generates dummy orders.
--
-- Default accounts (passwords are bcrypt-hashed):
--   admin@marketplace.local      / Admin123!
--   customer1@marketplace.local  / Customer123!
--   customer2@marketplace.local  / Customer123!

INSERT INTO users (name, email, password, role, created_at, updated_at) VALUES
('Administrator', 'admin@marketplace.local',     '$2a$10$kLTBMM1LG5bhUDtO9CWin.ja94Sw1eKDHbin2Y2sdjlKfv..nAq4q', 'admin',    NOW(), NOW()),
('Customer One',  'customer1@marketplace.local', '$2a$10$Uy0waZnWBEYAR8Q32lAZY.s0AFPx6ui6Xb7kE4k0BSE4KQqlPYUVq', 'customer', NOW(), NOW()),
('Customer Two',  'customer2@marketplace.local', '$2a$10$Uy0waZnWBEYAR8Q32lAZY.s0AFPx6ui6Xb7kE4k0BSE4KQqlPYUVq', 'customer', NOW(), NOW());

INSERT INTO products (name, description, price, stock, image_url, category, created_at, updated_at) VALUES
('Mechanical Keyboard', 'RGB hot-swappable mechanical keyboard with blue switches.', 750000, 40, 'https://picsum.photos/seed/product-1/400',  'Electronics', NOW(), NOW()),
('Gaming Mouse',        '16000 DPI ergonomic gaming mouse with programmable buttons.', 350000, 60, 'https://picsum.photos/seed/product-2/400',  'Electronics', NOW(), NOW()),
('Monitor 24 Inch',     '24-inch Full HD IPS monitor, 75Hz, thin bezel.', 1750000, 25, 'https://picsum.photos/seed/product-3/400',  'Electronics', NOW(), NOW()),
('USB Hub',             '7-port USB 3.0 hub with individual power switches.', 180000, 80, 'https://picsum.photos/seed/product-4/400',  'Accessories', NOW(), NOW()),
('Laptop Stand',        'Aluminium adjustable laptop stand for better ergonomics.', 220000, 55, 'https://picsum.photos/seed/product-5/400',  'Accessories', NOW(), NOW()),
('SSD 1TB',             '1TB NVMe M.2 SSD, read speeds up to 3500MB/s.', 1450000, 35, 'https://picsum.photos/seed/product-6/400',  'Storage', NOW(), NOW()),
('Webcam',              '1080p Full HD webcam with built-in noise-reducing microphone.', 425000, 45, 'https://picsum.photos/seed/product-7/400',  'Electronics', NOW(), NOW()),
('Headset',             'Over-ear wired headset with 7.1 surround sound.', 480000, 50, 'https://picsum.photos/seed/product-8/400',  'Audio', NOW(), NOW()),
('Power Bank',          '20000mAh power bank with fast charging and USB-C PD.', 320000, 70, 'https://picsum.photos/seed/product-9/400',  'Accessories', NOW(), NOW()),
('Smart Watch',         'Fitness smart watch with heart-rate and SpO2 monitoring.', 899000, 30, 'https://picsum.photos/seed/product-10/400', 'Wearables', NOW(), NOW()),
('Wireless Earbuds',    'True wireless earbuds with active noise cancellation.', 650000, 65, 'https://picsum.photos/seed/product-11/400', 'Audio', NOW(), NOW()),
('Router WiFi',         'AC1200 dual-band WiFi router with 4 gigabit ports.', 540000, 28, 'https://picsum.photos/seed/product-12/400', 'Networking', NOW(), NOW()),
('External HDD',        '2TB portable external hard drive, USB 3.0.', 980000, 33, 'https://picsum.photos/seed/product-13/400', 'Storage', NOW(), NOW()),
('Microphone',          'USB condenser microphone for streaming and podcasts.', 720000, 22, 'https://picsum.photos/seed/product-14/400', 'Audio', NOW(), NOW()),
('Ring Light',          '10-inch LED ring light with adjustable tripod stand.', 250000, 48, 'https://picsum.photos/seed/product-15/400', 'Accessories', NOW(), NOW()),
('Mouse Pad',           'Extended XL gaming mouse pad with stitched edges.', 120000, 100, 'https://picsum.photos/seed/product-16/400', 'Accessories', NOW(), NOW()),
('Laptop Backpack',     'Water-resistant laptop backpack with USB charging port.', 380000, 52, 'https://picsum.photos/seed/product-17/400', 'Bags', NOW(), NOW()),
('Cooling Pad',         'Laptop cooling pad with 5 silent fans and LED lighting.', 210000, 44, 'https://picsum.photos/seed/product-18/400', 'Accessories', NOW(), NOW()),
('Type C Cable',        '2m braided USB Type-C fast charging cable.', 75000, 150, 'https://picsum.photos/seed/product-19/400', 'Cables', NOW(), NOW()),
('HDMI Cable',          '3m 4K@60Hz high-speed HDMI 2.0 cable.', 95000, 140, 'https://picsum.photos/seed/product-20/400', 'Cables', NOW(), NOW());

INSERT INTO agencies (name, jurisdiction, phone, email, address, avg_response_day)
VALUES
    ('Dinas Bina Marga DKI Jakarta (Roads & Sidewalks)',
     'Jalan rusak, lubang, trotoar, jembatan. Repairs roads, potholes, sidewalks and bridges.',
     '+62213845120', 'pengaduan@binamarga.jakarta.go.id',
     'Jl. Taman Jatibaru No. 1, Jakarta Pusat', 2.1),

    ('Perumda PAM JAYA (Clean Drinking Water)',
     'Air bersih, pipa bocor, air mati, air keruh. Handles water supply, leaking pipes and water quality.',
     '+62215704250', 'layanan@pamjaya.co.id',
     'Jl. Penjernihan II, Pejompongan, Jakarta Pusat', 1.4),

    ('Dinas Perhubungan DKI Jakarta (PJU & Traffic)',
     'Lampu jalan mati, rambu, lampu lalu lintas, parkir liar. Handles street lighting and traffic.',
     '+62213501349', 'dispatch@dishub.jakarta.go.id',
     'Jl. Taman Jatibaru No. 1, Jakarta Pusat', 1.8),

    ('Dinas Lingkungan Hidup DKI Jakarta (Waste & Rivers)',
     'Sampah, kebersihan, sungai, pencemaran. Handles waste collection, river cleaning and pollution.',
     '+62218092740', 'satgas.kebersihan@lingkunganhidup.jakarta.go.id',
     'Jl. Mandala V No. 67, Cililitan, Jakarta Timur', 1.6),

    ('Dinas Pertamanan dan Hutan Kota DKI Jakarta',
     'Pohon tumbang, taman, pemangkasan pohon, hutan kota. Maintains parks, street trees and urban forests.',
     '+62215328454', 'forestry@pertamanan.jakarta.go.id',
     'Jl. K.S. Tubun No. 1, Jakarta Barat', 2.8),

    ('Satpol PP Provinsi DKI Jakarta (Public Order)',
     'Ketertiban umum, kebisingan, PKL liar, bangunan liar. Enforces public order and local regulations.',
     '+62213822255', 'pengaduan@satpolpp.jakarta.go.id',
     'Jl. Kebon Sirih No. 18, Jakarta Pusat', 2.3),

    ('Dinas Cipta Karya, Tata Ruang & Pertanahan (Citata)',
     'Bangunan, izin mendirikan bangunan, tata ruang, pertanahan. Oversees buildings, zoning and land use.',
     '+62213822081', 'pengaduan@citata.jakarta.go.id',
     'Jl. Taman Jatibaru No. 1, Jakarta Pusat', 2.6)
ON CONFLICT (email) DO NOTHING;
-- Seed data awal SkillProf.
-- Idempotent: aman dijalankan berulang kali (ON CONFLICT DO NOTHING).
-- Jalankan setelah semua migration up:
--   psql "$DSN" -f seeds/000001_seed_initial_data.sql

-- Roles
INSERT INTO roles (name, description) VALUES
    ('admin',     'Administrator: mengelola pengguna, role, kategori, dan data pendukung'),
    ('student',   'Mahasiswa: mengelola portofolio, kompetensi, bukti, dan pengajuan validasi'),
    ('validator', 'Validator: memeriksa pengajuan dan memberikan keputusan validasi')
ON CONFLICT (name) DO NOTHING;

-- Kategori portofolio
INSERT INTO categories (name, description) VALUES
    ('Academic',      'Kegiatan dan capaian akademik'),
    ('Competition',   'Kompetisi dan perlombaan'),
    ('Organization',  'Kegiatan organisasi kemahasiswaan'),
    ('Project',       'Proyek perangkat lunak, penelitian, dan karya lainnya'),
    ('Certification', 'Sertifikasi, pelatihan, workshop, dan seminar'),
    ('Volunteer',     'Kegiatan relawan dan pengabdian masyarakat')
ON CONFLICT (name) DO NOTHING;

-- Kategori kompetensi
INSERT INTO competency_categories (name, description) VALUES
    ('Technical Skills',       'Keterampilan teknis umum'),
    ('Soft Skills',            'Keterampilan non-teknis'),
    ('Communication',          'Kemampuan komunikasi'),
    ('Leadership',             'Kepemimpinan dan manajemen tim'),
    ('Programming',            'Pemrograman dan pengembangan perangkat lunak'),
    ('Database Management',    'Perancangan dan pengelolaan basis data')
ON CONFLICT (name) DO NOTHING;

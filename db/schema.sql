-- Clarizen clone schema (login → dashboard → timesheet)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS projects (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    customer TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN DEFAULT true
);

CREATE TABLE IF NOT EXISTS work_items (
    id SERIAL PRIMARY KEY,
    project_id INTEGER REFERENCES projects(id),
    name TEXT NOT NULL,
    due_date DATE,
    min_reported DATE,
    max_reported DATE,
    -- grid jam per hari (Mon..Sun) dalam menit
    mon_mins INTEGER DEFAULT 0,
    tue_mins INTEGER DEFAULT 0,
    wed_mins INTEGER DEFAULT 0,
    thu_mins INTEGER DEFAULT 0,
    fri_mins INTEGER DEFAULT 0,
    sat_mins INTEGER DEFAULT 0,
    sun_mins INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS timesheet_entries (
    id SERIAL PRIMARY KEY,
    work_item_id INTEGER REFERENCES work_items(id),
    entry_date DATE NOT NULL,
    minutes INTEGER NOT NULL DEFAULT 0,
    note TEXT NOT NULL DEFAULT '',
    UNIQUE (work_item_id, entry_date)
);

-- Seed: admin + data asli dari analisa Clarizen (user Bayu, org PT. SOLTIUS)
INSERT INTO users (username, password_hash, full_name, role) VALUES
  ('admin', '$2a$10$placeholder', 'Bayu Indrawan', 'admin')
ON CONFLICT (username) DO NOTHING;

INSERT INTO projects (name, customer) VALUES
  ('SME - AMC : License, Jan 2026 - Dec 2026 Intecs Teknikatama Industri SO 2686004933', 'Intecs Teknikatama Industri. PT'),
  ('SME - AMC & AMS PRESALES SME 2026', ''),
  ('Non Project Work', ''),
  ('Development Product - AI Report Analysis 2026', ''),
  ('[SME] SBO Integration with Bank BCA KHONG GUAN BISCUIT FACTORY SO 2668000487', 'Khong Guan Biscuit Factory Indonesia'),
  ('ENTERPRISE -PRESALES-2026', 'Presales Catur Langgeng Abadi (CLA)'),
  ('[SME] SBO Integration with Bank BCA Serena Indopangan SO 2668000488', 'Serena Indopangan Industri')
ON CONFLICT DO NOTHING;

INSERT INTO work_items (project_id, name, due_date) VALUES
  (1, 'AMC - Activity', '2026-12-31'),
  (2, 'Assesment SAH - Integrasi with Bank BNI', NULL),
  (2, 'Assessment Reimbursement PT. Dermanesia', NULL),
  (3, 'Bench Time', NULL),
  (4, 'Development', NULL),
  (5, 'Final Preparation', NULL),
  (6, 'Presales Catur Langgeng Abadi (CLA)', NULL),
  (7, 'Realization & Develop Bank Integ', NULL)
ON CONFLICT DO NOTHING;

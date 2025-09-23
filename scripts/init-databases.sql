-- ==========================================
-- Database and User Setup for DCC and OpenFGA
-- ==========================================

-- Create databases (ignore errors if they already exist)
SELECT 'CREATE DATABASE dcc' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'dcc')\gexec
SELECT 'CREATE DATABASE openfga' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'openfga')\gexec
SELECT 'CREATE DATABASE authelia' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'authelia')\gexec

-- Create users with proper permissions (ignore errors if they already exist)
DO
$$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'dcc_user') THEN
    CREATE USER dcc_user WITH PASSWORD 'dcc_password';
  END IF;
END
$$;

DO
$$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'openfga_user') THEN
    CREATE USER openfga_user WITH PASSWORD 'openfga_password';
  END IF;
END
$$;

DO
$$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'authelia_user') THEN
    CREATE USER authelia_user WITH PASSWORD 'authelia_password';
  END IF;
END
$$;

-- Grant database permissions
GRANT ALL PRIVILEGES ON DATABASE dcc TO dcc_user;
GRANT ALL PRIVILEGES ON DATABASE openfga TO openfga_user;
GRANT ALL PRIVILEGES ON DATABASE authelia TO authelia_user;

-- Connect to dcc database and set permissions
\c dcc;
GRANT ALL PRIVILEGES ON SCHEMA public TO dcc_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO dcc_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO dcc_user;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO dcc_user;

-- Set default privileges for future objects in dcc
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON TABLES TO dcc_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON SEQUENCES TO dcc_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON FUNCTIONS TO dcc_user;

-- Connect to openfga database and set permissions
\c openfga;
GRANT ALL PRIVILEGES ON SCHEMA public TO openfga_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO openfga_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO openfga_user;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO openfga_user;

-- Set default privileges for future objects in openfga
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON TABLES TO openfga_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON SEQUENCES TO openfga_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON FUNCTIONS TO openfga_user;

-- Connect to authelia database and set permissions
\c authelia;
GRANT ALL PRIVILEGES ON SCHEMA public TO authelia_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO authelia_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO authelia_user;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO authelia_user;

-- Set default privileges for future objects in authelia
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON TABLES TO authelia_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON SEQUENCES TO authelia_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON FUNCTIONS TO authelia_user;
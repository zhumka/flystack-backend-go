-- Откат начальной схемы. Порядок обратный созданию из-за внешних ключей.
DROP TABLE IF EXISTS site_content;
DROP TABLE IF EXISTS leads;
DROP TABLE IF EXISTS reviews;
DROP TABLE IF EXISTS works;
DROP TABLE IF EXISTS email_verifications;
DROP TABLE IF EXISTS users;

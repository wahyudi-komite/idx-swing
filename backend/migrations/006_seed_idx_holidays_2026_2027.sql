-- Seed IDX (BEI) trading holidays for June-December 2026 and full year 2027.
-- Dates follow the BEI holiday calendar (2027 based on SKB 3 Menteri).
-- Re-check against official announcements on idx.co.id each year and add revisions via a new migration.
INSERT INTO idx_trading_calendar (trading_date, is_trading_day, holiday_name, source) VALUES
    ('2026-06-16', FALSE, 'Tahun Baru Islam 1448 H', 'idx_calendar'),
    ('2026-08-17', FALSE, 'Hari Kemerdekaan RI', 'idx_calendar'),
    ('2026-08-25', FALSE, 'Maulid Nabi Muhammad SAW', 'idx_calendar'),
    ('2026-12-24', FALSE, 'Cuti Bersama Natal', 'idx_calendar'),
    ('2026-12-25', FALSE, 'Hari Raya Natal', 'idx_calendar'),
    ('2026-12-31', FALSE, 'Libur Bursa Akhir Tahun', 'idx_calendar'),
    ('2027-01-01', FALSE, 'Tahun Baru Masehi', 'idx_calendar'),
    ('2027-01-05', FALSE, 'Isra Mikraj', 'idx_calendar'),
    ('2027-02-05', FALSE, 'Cuti Bersama Imlek', 'idx_calendar'),
    ('2027-03-08', FALSE, 'Hari Suci Nyepi', 'idx_calendar'),
    ('2027-03-09', FALSE, 'Cuti Bersama Idul Fitri', 'idx_calendar'),
    ('2027-03-10', FALSE, 'Idul Fitri', 'idx_calendar'),
    ('2027-03-11', FALSE, 'Idul Fitri', 'idx_calendar'),
    ('2027-03-12', FALSE, 'Cuti Bersama Idul Fitri', 'idx_calendar'),
    ('2027-03-15', FALSE, 'Cuti Bersama Idul Fitri', 'idx_calendar'),
    ('2027-03-25', FALSE, 'Cuti Bersama Wafat Yesus Kristus', 'idx_calendar'),
    ('2027-03-26', FALSE, 'Wafat Yesus Kristus', 'idx_calendar'),
    ('2027-05-06', FALSE, 'Kenaikan Yesus Kristus', 'idx_calendar'),
    ('2027-05-17', FALSE, 'Idul Adha', 'idx_calendar'),
    ('2027-05-18', FALSE, 'Cuti Bersama Idul Adha', 'idx_calendar'),
    ('2027-05-19', FALSE, 'Cuti Bersama Waisak', 'idx_calendar'),
    ('2027-05-20', FALSE, 'Hari Raya Waisak', 'idx_calendar'),
    ('2027-06-01', FALSE, 'Hari Lahir Pancasila', 'idx_calendar'),
    ('2027-08-17', FALSE, 'Hari Kemerdekaan RI', 'idx_calendar'),
    ('2027-12-24', FALSE, 'Cuti Bersama Natal', 'idx_calendar'),
    ('2027-12-31', FALSE, 'Libur Bursa Akhir Tahun', 'idx_calendar')
ON DUPLICATE KEY UPDATE
    is_trading_day = VALUES(is_trading_day),
    holiday_name = VALUES(holiday_name),
    source = VALUES(source);

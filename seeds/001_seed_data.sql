INSERT INTO email (id, email) VALUES
(1, 'owner1@example.com'),
(2, 'owner2@example.com')
ON CONFLICT (id) DO NOTHING;

INSERT INTO google_profile (id, computer_id, profile_id, status, description, create_at, window_position, email_id) VALUES
(1, 66560, 'Profile 1', 1, 'Primary profile', NOW() - INTERVAL '2 days', '--window-position=0,0', 1),
(2, 73380, 'Profile 2', 1, 'Secondary profile', NOW() - INTERVAL '1 days', '--window-position=800,0', 1),
(3, 43736, 'Automation Profile', 0, 'Disabled profile', NOW(), '--window-position=0,600', 2)
ON CONFLICT (id) DO NOTHING;

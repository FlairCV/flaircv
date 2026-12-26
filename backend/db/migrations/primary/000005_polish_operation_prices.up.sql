-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Prices for the generative "AI Polish" helpers on custom section entries and
-- education entries. Same rate as the other polish operations: charged on
-- platform AI, free with the user's own key.

INSERT INTO operation_prices (id, name, price, byok_price) VALUES
    ('polish_custom_section_entry', 'Custom Section Entry Polish', 0.0100, 0.0000),
    ('polish_education',            'Education Polish',            0.0100, 0.0000)
ON CONFLICT (id) DO NOTHING;

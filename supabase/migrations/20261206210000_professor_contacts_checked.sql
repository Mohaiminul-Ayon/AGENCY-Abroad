-- When the contact lookup (ORCID links, homepage email) last ran; null = never. Lets the
-- refresh tell "checked, nothing found" from "never checked" (rows saved before contacts).
alter table public.professors add column contacts_checked_at timestamptz;

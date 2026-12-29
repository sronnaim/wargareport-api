-- WargaReport schema (PostgreSQL)
 BEGIN;

-- Enums

CREATE TYPE account_roles AS ENUM ('citizen',
																																				'admin',
																																				'officer');


CREATE TYPE officer_levels AS ENUM ('lead',
																																					'officer');


CREATE TYPE report_priorities AS ENUM ('standard',
																																								'high',
																																								'low');


CREATE TYPE evidence_types AS ENUM ('image',
																																					'audio',
																																					'video');


CREATE TYPE pipeline_stages AS ENUM ('submitted',
																																						'verified',
																																						'dispatched',
																																						'fixed');


CREATE TYPE category_icons AS ENUM ('general',
																																					'water',
																																					'light',
																																					'trash',
																																					'tree',
																																					'sound',
																																					'building');


CREATE TYPE event_types AS ENUM ('statement',
																																		'status_change',
																																		'dispatch',
																																		'assignment');


CREATE TYPE notif_types AS ENUM ('status',
																																		'reply');

-- Reference tables

CREATE TABLE regencies (id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
																									name varchar(200) NOT NULL);


CREATE TABLE districts (id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
																									name varchar(200) NOT NULL,
																									regency_id uuid NOT NULL REFERENCES regencies (id),
																									location point NOT NULL);


CREATE TABLE agencies (id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
																								name varchar(100) NOT NULL,
																								jurisdiction varchar(200) NOT NULL,
																								phone varchar(16) NOT NULL,
																								email varchar(100) NOT NULL UNIQUE,
																								address text NOT NULL,
																								avg_response_day decimal(3, 1) DEFAULT 1,
																								created_at timestamptz DEFAULT now(),
																								updated_at timestamptz DEFAULT now());


CREATE UNIQUE INDEX agencies_name_lower_key ON agencies (LOWER(name));


CREATE TABLE categories (id smallserial PRIMARY KEY,
																										name varchar(100) NOT NULL,
																										label varchar(100) NOT NULL,
																										description varchar(200) NOT NULL,
																										sla_hours smallint DEFAULT 24,
																										default_agency_id uuid NOT NULL REFERENCES agencies (id),
																										icon category_icons DEFAULT 'general',
																										deactivated_at timestamptz,
																										created_at timestamptz DEFAULT now(),
																										updated_at timestamptz DEFAULT now());


CREATE UNIQUE INDEX categories_name_lower_key ON categories (LOWER(name));


CREATE UNIQUE INDEX categories_label_lower_key ON categories (LOWER(label));


CREATE TABLE statuses (id smallserial PRIMARY KEY,
																								label varchar(20) NOT NULL UNIQUE,
																								description varchar(200) NOT NULL,
																								stage pipeline_stages NOT NULL);

-- Accounts and role profiles

CREATE TABLE accounts (id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
																								email varchar(100) NOT NULL UNIQUE,
																								password_hash varchar(255) NOT NULL,
																								role account_roles NOT NULL,
																								created_at timestamptz DEFAULT now());


CREATE TABLE sessions
		(token text PRIMARY KEY,
				account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE);


CREATE TABLE citizens
		(account_id uuid PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
				full_name varchar(200) NOT NULL,
				phone varchar(16) NOT NULL UNIQUE,
				avatar text, nik char(16) UNIQUE,
				updated_at timestamptz DEFAULT now());


CREATE TABLE admins
		(account_id uuid PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
				full_name varchar(200) NOT NULL);


CREATE TABLE officers
		(account_id uuid PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
				full_name varchar(200) NOT NULL,
				agency_id uuid NOT NULL REFERENCES agencies (id),
				phone varchar(16) NOT NULL,
				level officer_levels DEFAULT 'officer',
				badge_id varchar(15) NOT NULL UNIQUE,
				deactivated_at timestamptz);


CREATE TABLE notif_preferences
		(citizen_id uuid PRIMARY KEY REFERENCES citizens (account_id) ON DELETE CASCADE,
				status_updates boolean DEFAULT false,
				urgent_alerts boolean DEFAULT false,
				weekly_digest boolean DEFAULT false);

-- Reports and related tables

CREATE TABLE reports (id varchar(13) PRIMARY KEY,
																							title varchar(200) NOT NULL,
																							details text NOT NULL,
																							is_anon boolean DEFAULT false,
																							district_id uuid NOT NULL REFERENCES districts (id),
																							category_id smallint NOT NULL REFERENCES categories (id),
																							address text NOT NULL, long decimal(9, 6) NOT NULL,
																							lat decimal(9, 6) NOT NULL,
																							full_name varchar(200) NOT NULL,
																							email varchar(100) NOT NULL,
																							phone varchar(16),
																							status_id smallint NOT NULL DEFAULT 1 REFERENCES statuses (id),
																							email_alert boolean DEFAULT true,
																							sms_alert boolean DEFAULT true,
																							citizen_id uuid NOT NULL REFERENCES citizens (account_id),
																							officer_id uuid REFERENCES officers (account_id),
																							agency_id uuid REFERENCES agencies (id),
																							priority report_priorities DEFAULT 'standard',
																							due_at timestamptz,
																							created_at timestamptz DEFAULT now(),
																							updated_at timestamptz DEFAULT now());


CREATE TABLE upvotes
		(citizen_id uuid NOT NULL REFERENCES citizens (account_id) ON DELETE CASCADE,
				report_id varchar(13) NOT NULL REFERENCES reports (id) ON DELETE CASCADE,
				created_at timestamptz DEFAULT now(),
				PRIMARY KEY (citizen_id,
																		report_id));


CREATE TABLE evidences
		(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
				filename varchar(200) NOT NULL,
				description varchar(200) NOT NULL,
				type evidence_types NOT NULL,
				size integer NOT NULL,
				url text NOT NULL,
				report_id varchar(13) NOT NULL REFERENCES reports (id) ON DELETE CASCADE,
				created_at timestamptz DEFAULT now());


CREATE TABLE action_logs
		(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
				report_id varchar(13) NOT NULL REFERENCES reports (id) ON DELETE CASCADE,
				actor_id uuid NOT NULL REFERENCES accounts (id),
				title varchar(200) NOT NULL,
				type event_types NOT NULL,
				from_status_id smallint REFERENCES statuses (id),
				to_status_id smallint REFERENCES statuses (id),
				is_public boolean DEFAULT true,
				details jsonb,
				note text DEFAULT '',
				created_at timestamptz DEFAULT now());


CREATE TABLE notifications
		(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
				citizen_id uuid NOT NULL REFERENCES citizens (account_id) ON DELETE CASCADE,
				type notif_types NOT NULL,
				report_id varchar(13) NOT NULL REFERENCES reports (id) ON DELETE CASCADE,
				report_status_id smallint NOT NULL REFERENCES statuses (id),
				title varchar(100) NOT NULL,
				details jsonb,
				read_at timestamptz,
				created_at timestamptz DEFAULT now());


COMMIT;
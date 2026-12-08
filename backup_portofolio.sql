--
-- PostgreSQL database dump
--

\restrict JFwzlMiHlfsK2LCOWU5uTVLNBEEVSJs6Hb2wpa40vgEfVnFMXg8qkTESf852WLk

-- Dumped from database version 16.14 (Ubuntu 16.14-0ubuntu0.24.04.1)
-- Dumped by pg_dump version 16.14 (Ubuntu 16.14-0ubuntu0.24.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

ALTER TABLE IF EXISTS ONLY public.work_experiences DROP CONSTRAINT IF EXISTS work_experiences_user_id_fkey;
ALTER TABLE IF EXISTS ONLY public.user_sessions DROP CONSTRAINT IF EXISTS user_sessions_user_id_fkey;
ALTER TABLE IF EXISTS ONLY public.profile_photos DROP CONSTRAINT IF EXISTS profile_photos_user_id_fkey;
DROP INDEX IF EXISTS public.idx_work_experiences_user_id;
DROP INDEX IF EXISTS public.idx_work_experiences_slug;
DROP INDEX IF EXISTS public.idx_user_sessions_user_id;
DROP INDEX IF EXISTS public.idx_user_sessions_expires_at;
DROP INDEX IF EXISTS public.idx_contact_messages_is_read;
ALTER TABLE IF EXISTS ONLY public.work_experiences DROP CONSTRAINT IF EXISTS work_experiences_pkey;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_username_key;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_pkey;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_email_key;
ALTER TABLE IF EXISTS ONLY public.user_sessions DROP CONSTRAINT IF EXISTS user_sessions_pkey;
ALTER TABLE IF EXISTS ONLY public.technologies DROP CONSTRAINT IF EXISTS technologies_pkey;
ALTER TABLE IF EXISTS ONLY public.technologies DROP CONSTRAINT IF EXISTS technologies_name_key;
ALTER TABLE IF EXISTS ONLY public.profile_photos DROP CONSTRAINT IF EXISTS profile_photos_user_id_key;
ALTER TABLE IF EXISTS ONLY public.profile_photos DROP CONSTRAINT IF EXISTS profile_photos_pkey;
ALTER TABLE IF EXISTS ONLY public.marquee_items DROP CONSTRAINT IF EXISTS marquee_items_pkey;
ALTER TABLE IF EXISTS ONLY public.contact_messages DROP CONSTRAINT IF EXISTS contact_messages_pkey;
DROP TABLE IF EXISTS public.work_experiences;
DROP TABLE IF EXISTS public.users;
DROP TABLE IF EXISTS public.user_sessions;
DROP TABLE IF EXISTS public.technologies;
DROP TABLE IF EXISTS public.profile_photos;
DROP TABLE IF EXISTS public.marquee_items;
DROP TABLE IF EXISTS public.contact_messages;
SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: contact_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.contact_messages (
    id uuid NOT NULL,
    sender_name character varying(150) NOT NULL,
    sender_email character varying(150) NOT NULL,
    company_name character varying(150) DEFAULT ''::character varying NOT NULL,
    subject character varying(200) DEFAULT ''::character varying NOT NULL,
    message text NOT NULL,
    attachment_url text DEFAULT ''::text NOT NULL,
    is_read boolean DEFAULT false NOT NULL,
    read_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: marquee_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.marquee_items (
    id uuid NOT NULL,
    items jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: profile_photos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.profile_photos (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    photo_url text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: technologies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.technologies (
    id uuid NOT NULL,
    name character varying(100) NOT NULL,
    data jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_sessions (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    user_agent text DEFAULT ''::text NOT NULL,
    ip_address character varying(64) DEFAULT ''::character varying NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid NOT NULL,
    name character varying(150) NOT NULL,
    username character varying(50) NOT NULL,
    phone character varying(30) DEFAULT ''::character varying NOT NULL,
    email character varying(150) NOT NULL,
    linkedin character varying(255) DEFAULT ''::character varying NOT NULL,
    telegram character varying(100) DEFAULT ''::character varying NOT NULL,
    role character varying(30) DEFAULT 'user'::character varying NOT NULL,
    password_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    about_me text DEFAULT ''::text NOT NULL
);


--
-- Name: work_experiences; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_experiences (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    company_name character varying(150) NOT NULL,
    "position" character varying(150) DEFAULT ''::character varying NOT NULL,
    start_date date NOT NULL,
    end_date date,
    is_current boolean DEFAULT false NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    thumbnail_url jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    slug character varying(200) NOT NULL
);


--
-- Data for Name: contact_messages; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.contact_messages (id, sender_name, sender_email, company_name, subject, message, attachment_url, is_read, read_at, created_at) FROM stdin;
01a24ee6-79ff-7edd-8a80-3fb29abe0c70	John Doe	john@gmail.com	Jakarta	Recruitment	Halo bapak Rizky	/uploads/inquiries/1796620054452638017.docx	t	2026-12-07 12:08:50.104267+07	2026-12-07 12:07:37.091378+07
\.


--
-- Data for Name: marquee_items; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.marquee_items (id, items, created_at, updated_at) FROM stdin;
01937480-0000-7000-8000-000000000010	["GOLANG", "GIN", "JAVASCRIPT", "NODE.JS", "HAPI.JS", "DOCKER", "REDIS", "SQL", "TAILWIND"]	2026-12-06 11:31:21.890574+07	2026-12-06 20:07:25.16282+07
\.


--
-- Data for Name: profile_photos; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.profile_photos (id, user_id, photo_url, created_at, updated_at) FROM stdin;
01a24ae2-e5be-78f4-9388-7342dc5f3f3d	01937480-0000-7000-8000-000000000001	/uploads/profile/01a24ae2-dd25-72ac-8843-f72d27858dfe.jpeg	2026-12-06 17:25:13.664845+07	2026-12-06 17:25:13.664845+07
\.


--
-- Data for Name: technologies; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.technologies (id, name, data, created_at, updated_at) FROM stdin;
01a24b13-1536-764f-868d-79cf31da82fd	Programming Languages	["Javascript", "Golang", "Typescript", "Node.js"]	2026-12-06 18:17:51.544198+07	2026-12-06 19:31:13.170975+07
01a24b14-0b58-7ac7-8d52-a9b5c919516d	Data & Cloud	["Docker", "SQL"]	2026-12-06 18:18:54.553203+07	2026-12-06 19:31:29.465926+07
01a24b14-9ab0-7226-8502-57168674de3f	Web Development Frameworks	["Next.js", "React", "Tailwind", "Bootstrap", "Gin", "Hapi.js"]	2026-12-06 18:19:31.248354+07	2026-12-06 19:52:32.825897+07
\.


--
-- Data for Name: user_sessions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.user_sessions (id, user_id, user_agent, ip_address, expires_at, created_at) FROM stdin;
01a24fd7-b8c3-7d14-a6a1-2df28dd76776	01937480-0000-7000-8000-000000000001	Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36	[::1]:53798	2026-12-14 16:31:07.33185+07	2026-12-07 16:31:07.331979+07
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.users (id, name, username, phone, email, linkedin, telegram, role, password_hash, created_at, updated_at, about_me) FROM stdin;
01937480-0000-7000-8000-000000000001	Rizky Purnama Sidiq	ikysidiq	+6285864809019	rpurnamasidiq@gmail.com	https://linkedin.com/in/rizkysidiq	@rizkysidiq	Fullstack-Developer	$2a$10$gjQ6LbJeiJCC3GxNbeiXFOyawmkFSwM9iOEJiOXrWIzep2tuQl0Ou	2026-12-06 14:03:19.122077+07	2026-12-07 12:59:14.280735+07	awdawdawd
\.


--
-- Data for Name: work_experiences; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.work_experiences (id, user_id, company_name, "position", start_date, end_date, is_current, description, thumbnail_url, created_at, updated_at, slug) FROM stdin;
01a24e94-63d9-7e6c-9188-e775a8c31976	01937480-0000-7000-8000-000000000001	PT KAI	HUMAS	2024-01-01	2024-12-31	f	awdawd	["/uploads/experiences/1796614674203417323.png"]	2026-12-07 10:37:57.469184+07	2026-12-07 10:37:57.469184+07	humas-pt-kai-01a24e94
01a24b1f-13eb-7a7a-9e31-a01b14570f16	01937480-0000-7000-8000-000000000001	Cipta Grafika	Fullstack Engineer	2025-10-06	\N	t	AWDawdawd	["/uploads/experiences/1796556649881503258.jpeg", "/uploads/experiences/1796628201673437196.jpg", "/uploads/experiences/1796628376199508743.png"]	2026-12-06 18:30:57.644774+07	2026-12-07 14:26:19.141055+07	pengalaman-kerja-cetakia
\.


--
-- Name: contact_messages contact_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contact_messages
    ADD CONSTRAINT contact_messages_pkey PRIMARY KEY (id);


--
-- Name: marquee_items marquee_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.marquee_items
    ADD CONSTRAINT marquee_items_pkey PRIMARY KEY (id);


--
-- Name: profile_photos profile_photos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.profile_photos
    ADD CONSTRAINT profile_photos_pkey PRIMARY KEY (id);


--
-- Name: profile_photos profile_photos_user_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.profile_photos
    ADD CONSTRAINT profile_photos_user_id_key UNIQUE (user_id);


--
-- Name: technologies technologies_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.technologies
    ADD CONSTRAINT technologies_name_key UNIQUE (name);


--
-- Name: technologies technologies_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.technologies
    ADD CONSTRAINT technologies_pkey PRIMARY KEY (id);


--
-- Name: user_sessions user_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_sessions
    ADD CONSTRAINT user_sessions_pkey PRIMARY KEY (id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: users users_username_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_username_key UNIQUE (username);


--
-- Name: work_experiences work_experiences_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_experiences
    ADD CONSTRAINT work_experiences_pkey PRIMARY KEY (id);


--
-- Name: idx_contact_messages_is_read; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_contact_messages_is_read ON public.contact_messages USING btree (is_read);


--
-- Name: idx_user_sessions_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_sessions_expires_at ON public.user_sessions USING btree (expires_at);


--
-- Name: idx_user_sessions_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_sessions_user_id ON public.user_sessions USING btree (user_id);


--
-- Name: idx_work_experiences_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_work_experiences_slug ON public.work_experiences USING btree (slug);


--
-- Name: idx_work_experiences_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_experiences_user_id ON public.work_experiences USING btree (user_id);


--
-- Name: profile_photos profile_photos_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.profile_photos
    ADD CONSTRAINT profile_photos_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_sessions user_sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_sessions
    ADD CONSTRAINT user_sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: work_experiences work_experiences_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_experiences
    ADD CONSTRAINT work_experiences_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict JFwzlMiHlfsK2LCOWU5uTVLNBEEVSJs6Hb2wpa40vgEfVnFMXg8qkTESf852WLk


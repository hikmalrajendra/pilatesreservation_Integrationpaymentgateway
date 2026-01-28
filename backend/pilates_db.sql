--
-- PostgreSQL database dump
--

\restrict oquNpttziDcXbrdO6xCbPUe3MBrAKjGtqNVPSDI6nLARefpOAF9tRThKUT2kMA2

-- Dumped from database version 18.1
-- Dumped by pg_dump version 18.1

-- Started on 2026-01-28 21:47:57

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- TOC entry 220 (class 1259 OID 16390)
-- Name: courts; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.courts (
    id integer NOT NULL,
    name text NOT NULL,
    capacity bigint NOT NULL,
    created_at timestamp without time zone,
    updated_at timestamp without time zone,
    deleted_at timestamp without time zone
);


ALTER TABLE public.courts OWNER TO postgres;

--
-- TOC entry 219 (class 1259 OID 16389)
-- Name: courts_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.courts_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.courts_id_seq OWNER TO postgres;

--
-- TOC entry 5035 (class 0 OID 0)
-- Dependencies: 219
-- Name: courts_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.courts_id_seq OWNED BY public.courts.id;


--
-- TOC entry 222 (class 1259 OID 16402)
-- Name: reservations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.reservations (
    id integer NOT NULL,
    date text NOT NULL,
    time_slot text NOT NULL,
    court_id bigint NOT NULL,
    customer_name text NOT NULL,
    customer_email text NOT NULL,
    customer_phone text NOT NULL,
    status text DEFAULT 'pending'::character varying,
    payment_status text DEFAULT 'pending'::character varying,
    order_id text,
    total_amount numeric NOT NULL,
    created_at timestamp without time zone,
    updated_at timestamp without time zone,
    deleted_at timestamp without time zone
);


ALTER TABLE public.reservations OWNER TO postgres;

--
-- TOC entry 221 (class 1259 OID 16401)
-- Name: reservations_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.reservations_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.reservations_id_seq OWNER TO postgres;

--
-- TOC entry 5036 (class 0 OID 0)
-- Dependencies: 221
-- Name: reservations_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.reservations_id_seq OWNED BY public.reservations.id;


--
-- TOC entry 4861 (class 2604 OID 16393)
-- Name: courts id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.courts ALTER COLUMN id SET DEFAULT nextval('public.courts_id_seq'::regclass);


--
-- TOC entry 4862 (class 2604 OID 16405)
-- Name: reservations id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reservations ALTER COLUMN id SET DEFAULT nextval('public.reservations_id_seq'::regclass);


--
-- TOC entry 5027 (class 0 OID 16390)
-- Dependencies: 220
-- Data for Name: courts; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.courts (id, name, capacity, created_at, updated_at, deleted_at) FROM stdin;
1	Court A	8	2026-01-28 18:47:04.518129	2026-01-28 18:47:04.518129	\N
2	Court B	10	2026-01-28 18:47:04.518129	2026-01-28 18:47:04.518129	\N
3	Court C	6	2026-01-28 18:47:04.518129	2026-01-28 18:47:04.518129	\N
4	Court D	8	2026-01-28 18:47:04.518129	2026-01-28 18:47:04.518129	\N
\.


--
-- TOC entry 5029 (class 0 OID 16402)
-- Dependencies: 222
-- Data for Name: reservations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.reservations (id, date, time_slot, court_id, customer_name, customer_email, customer_phone, status, payment_status, order_id, total_amount, created_at, updated_at, deleted_at) FROM stdin;
1	2026-01-28	07:00	1	John Doe	john@example.com	08123456789	pending	pending	PIL-20260128190936-2193358348	150000	2026-01-28 19:09:36.706929	2026-01-28 19:09:36.706929	\N
2	2026-01-28	07:00	2	bamal yagesya	bamalyagesya@gmail.com	082134259036	pending	pending	PIL-20260128191928-2426855207	0	2026-01-28 19:19:28.205483	2026-01-28 19:19:28.205483	\N
3	2026-01-29	08:00	1	bamal	bamalyagesya@gmail.com	082134259036	pending	pending	PIL-20260128193509-3379116927	0	2026-01-28 19:35:09.532582	2026-01-28 19:35:09.532582	\N
4	2026-01-30	07:00	1	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128194729-2385261421	0	2026-01-28 19:47:29.531199	2026-01-28 19:47:29.531199	\N
5	2026-01-28	07:00	3	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128182911-3518411126	150000	2026-01-28 18:29:11.874021	2026-01-28 18:29:11.874021	\N
6	2026-01-28	08:00	1	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128183652-2939411573	150000	2026-01-28 18:36:52.890402	2026-01-28 18:36:52.890402	\N
7	2026-01-30	07:00	2	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128184357-4036454296	150000	2026-01-28 18:43:57.768241	2026-01-28 18:43:57.768241	\N
8	2026-01-30	07:00	3	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128184545-417671420	150000	2026-01-28 18:45:45.456053	2026-01-28 18:45:45.456053	\N
9	2026-01-29	08:00	2	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128202731-1703584372	150000	2026-01-28 20:27:31.914139	2026-01-28 20:27:31.914139	\N
10	2026-02-01	08:00	1	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128203454-2011189586	150000	2026-01-28 20:34:54.740149	2026-01-28 20:34:54.740149	\N
11	2026-01-30	09:00	1	Hikmal Zulfa	hikmaljr15@gmail.com	082134259036	pending	pending	PIL-20260128211552-815604061	150000	2026-01-28 21:15:52.106689	2026-01-28 21:15:52.106689	\N
\.


--
-- TOC entry 5037 (class 0 OID 0)
-- Dependencies: 219
-- Name: courts_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.courts_id_seq', 4, true);


--
-- TOC entry 5038 (class 0 OID 0)
-- Dependencies: 221
-- Name: reservations_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.reservations_id_seq', 11, true);


--
-- TOC entry 4866 (class 2606 OID 16400)
-- Name: courts courts_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.courts
    ADD CONSTRAINT courts_pkey PRIMARY KEY (id);


--
-- TOC entry 4874 (class 2606 OID 16470)
-- Name: reservations reservations_order_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reservations
    ADD CONSTRAINT reservations_order_id_key UNIQUE (order_id);


--
-- TOC entry 4876 (class 2606 OID 16421)
-- Name: reservations reservations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reservations
    ADD CONSTRAINT reservations_pkey PRIMARY KEY (id);


--
-- TOC entry 4867 (class 1259 OID 16442)
-- Name: idx_courts_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_courts_deleted_at ON public.courts USING btree (deleted_at);


--
-- TOC entry 4868 (class 1259 OID 16446)
-- Name: idx_reservations_court_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_reservations_court_id ON public.reservations USING btree (court_id);


--
-- TOC entry 4869 (class 1259 OID 16443)
-- Name: idx_reservations_date; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_reservations_date ON public.reservations USING btree (date);


--
-- TOC entry 4870 (class 1259 OID 16477)
-- Name: idx_reservations_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_reservations_deleted_at ON public.reservations USING btree (deleted_at);


--
-- TOC entry 4871 (class 1259 OID 16467)
-- Name: idx_reservations_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_reservations_status ON public.reservations USING btree (status);


--
-- TOC entry 4872 (class 1259 OID 16476)
-- Name: idx_reservations_time_slot; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_reservations_time_slot ON public.reservations USING btree (time_slot);


--
-- TOC entry 4877 (class 2606 OID 16471)
-- Name: reservations fk_reservations_court; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reservations
    ADD CONSTRAINT fk_reservations_court FOREIGN KEY (court_id) REFERENCES public.courts(id);


--
-- TOC entry 4878 (class 2606 OID 16448)
-- Name: reservations reservations_court_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.reservations
    ADD CONSTRAINT reservations_court_id_fkey FOREIGN KEY (court_id) REFERENCES public.courts(id);


-- Completed on 2026-01-28 21:47:57

--
-- PostgreSQL database dump complete
--

\unrestrict oquNpttziDcXbrdO6xCbPUe3MBrAKjGtqNVPSDI6nLARefpOAF9tRThKUT2kMA2


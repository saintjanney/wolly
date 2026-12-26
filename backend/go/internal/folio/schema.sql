create schema folio;
create table folio.sources (
  id                    text primary key,
  name                  text not null,
  home_url              text not null,
  strategy              text not null check (strategy in ('rss', 'api', 'scrape', 'sitemap')),
  feed_url              text,
  config                jsonb not null default '{}'::jsonb,
  http_cache            jsonb not null default '{}'::jsonb,
  enabled               boolean not null default true,
  last_fetched_at       timestamptz,
  last_status           text,
  consecutive_failures  integer not null default 0
);

comment on column folio.sources.config is
  'Per-strategy configuration. rss: {categories:[...]} or {feeds:[...]}. '
  'api: {base_url, section_ids:[...]}. scrape/sitemap: {sitemap_url, section_paths:[...]}.';
comment on column folio.sources.http_cache is
  'url -> {etag, last_modified} from the previous fetch, replayed as '
  'If-None-Match / If-Modified-Since.';

create table folio.articles (
  id               bigint generated always as identity primary key,
  source_id        text not null references folio.sources(id),
  url              text not null,
  url_hash         text not null unique,          -- sha256 of the canonical URL
  title            text not null,
  summary          text,
  body             text,                          -- nulled out by the retention sweep
  author           text,
  section          text,
  syndicated_from  text,                          -- originating outlet for wire copy
  published_at     timestamptz,
  fetched_at       timestamptz not null default now(),
  title_norm       text generated always as (
                     left(btrim(regexp_replace(lower(title), '[^a-z0-9]+', ' ', 'g')), 80)
                   ) stored
);

create index articles_published_idx on folio.articles (published_at desc);
create index articles_source_published_idx on folio.articles (source_id, published_at desc);
-- Supports the 48-hour near-duplicate title check.
create index articles_title_norm_idx on folio.articles (title_norm, published_at desc);

create table folio.daily_stories (
  story_date          date not null,
  audience            text not null check (audience in ('kids','teens','adults')),
  primary key (story_date,audience),
  source_names        text[] not null default '{}',
  word_count          integer not null check (word_count > 0),
  reading_minutes     integer not null check (reading_minutes > 0),
  like_count          integer not null default 0,
  title               text not null,
  body                text not null,
  themes              text[] not null default '{}',
  source_article_ids  bigint[],
  model               text not null,
  prompt_version      text not null,
  generated_at        timestamptz not null default now(),
  token_usage         jsonb
);

create table folio.job_runs (
  id              bigint generated always as identity primary key,
  job             text not null,
  scheduled_at    timestamptz not null,
  unique(job,scheduled_at),
  source_id       text,
  started_at      timestamptz not null default now(),
  finished_at     timestamptz,
  status          text,
  items_found     integer,
  items_inserted  integer,
  error           text
);

create index job_runs_started_idx on folio.job_runs (started_at desc);
create index job_runs_job_started_idx on folio.job_runs (job, started_at desc);


create table folio.story_likes (
  story_date date not null,
  audience text not null,
  visitor text not null check(length(visitor) between 8 and 64),
  created_at timestamptz not null default now(),
  primary key(story_date,audience,visitor),
  foreign key(story_date,audience) references folio.daily_stories(story_date,audience) on delete cascade
);

insert into folio.sources (id, name, home_url, strategy, feed_url, config) values

  -- Full body in content:encoded. The only source that emits ETag/Last-Modified
  -- and answers 304.
  ('myjoyonline', 'MyJoyOnline', 'https://www.myjoyonline.com',
   'rss', 'https://www.myjoyonline.com/feed/',
   '{}'::jsonb),

  -- RSS is disabled; /feed 302s to the homepage. The WordPress REST API is open,
  -- caps per_page at 100, and supports ?after= for incremental fetch.
  ('citinewsroom', 'Citinewsroom', 'https://citinewsroom.com',
   'api', null,
   jsonb_build_object(
     'kind', 'wp-rest',
     'base_url', 'https://citinewsroom.com/wp-json/wp/v2/posts',
     'per_page', 100
   )),
   -- The _fields list deliberately lives in the adapter, not here: it has to
   -- match the fields the mapper reads, and a config copy of it silently
   -- drifted once already (it asked for `categories`, which are numeric ids,
   -- while the mapper reads `class_list`, so every row lost its section).

  -- No feed. Sitemaps are ~3 weeks stale with bulk-stamped lastmod, so discovery
  -- comes off the homepage and section pages, and published_at off each article's
  -- article:published_time meta. robots.txt disallows /api/. Article pages are
  -- ~280 KB, hence the per-run cap and the 60 minute interval.
  ('bft', 'Business & Financial Times', 'https://thebftonline.com',
   'scrape', null,
   jsonb_build_object(
     'index_paths', jsonb_build_array('/', '/markets'),
     'article_link_pattern', '/article/',
     'max_article_fetches_per_run', 10
   )),

  -- Joomla. The site-root feed returns zero items; only category feeds carry
  -- articles, with near-full body in <description>. No ETag. The bare 'news'
  -- feed is truncated to ~680 chars and is deliberately excluded.
  ('graphic', 'Graphic Online', 'https://www.graphic.com.gh',
   'rss', null,
   jsonb_build_object(
     'feeds', jsonb_build_array(
       'https://www.graphic.com.gh/news/politics.feed?type=rss',
       'https://www.graphic.com.gh/news/general-news.feed?type=rss',
       'https://www.graphic.com.gh/business/business-news.feed?type=rss',
       'https://www.graphic.com.gh/sports.feed?type=rss',
       'https://www.graphic.com.gh/entertainment.feed?type=rss',
       'https://www.graphic.com.gh/news/education.feed?type=rss'
     )
   )),

  -- JSON API, robots.txt on the API host allows all. Sections 6 (empty) and 8
  -- (stale since 2020) are deliberately excluded. Canonicalise on article_id:
  -- the site and the API expose the same article at two different URLs.
  ('peacefm', 'Peace FM Online', 'https://www.peacefmonline.com',
   'api', null,
   jsonb_build_object(
     'kind', 'articles-engine',
     'base_url', 'https://articles-engine.peacefmonline.com',
     'section_ids', jsonb_build_array(1, 2, 3, 4, 5, 7),
     'page_size', 50
   )),

  -- No feed. Flat sitemap for discovery, article:published_time for dates.
  -- Low volume (826 lifetime URLs), so a 6 hour cadence is ample. robots.txt
  -- blocks GPTBot and CCBot; see the recorded decision in docs/sources.md.
  -- Headline and summary only, never body, when building the story prompt.
  ('fourthestate', 'The Fourth Estate', 'https://thefourthestategh.com',
   'sitemap', null,
   jsonb_build_object(
     'sitemap_url', 'https://thefourthestategh.com/sitemap.xml',
     'max_article_fetches_per_run', 10,
     'body_allowed', false
   ));

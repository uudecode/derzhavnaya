-- Public records only: never export email addresses, unpublished submissions,
-- or auxiliary/old moderation tables to the translator.
SELECT json_build_object('talks', (
    SELECT json_agg(t ORDER BY id)
    FROM (SELECT id,data_q,data_a,name,question,answer
          FROM public.hram_talk WHERE flag=1) t
));

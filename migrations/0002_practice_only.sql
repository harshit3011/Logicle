-- Challenges marked `practice_only: true` in their frontmatter: never scheduled as a daily,
-- always available in practice.
ALTER TABLE challenges ADD COLUMN practice_only boolean NOT NULL DEFAULT false;

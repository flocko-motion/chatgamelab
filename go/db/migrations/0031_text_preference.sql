-- Text length and style (#264): how much and in which language style a game
-- tells. A player's own preference, NULL: none; and a workshop's default for
-- players without one, NULL: normal.
ALTER TABLE app_user
    ADD COLUMN text_length text CHECK (text_length IN ('short', 'normal', 'long')),
    ADD COLUMN text_style  text CHECK (text_style IN ('simple', 'normal', 'literary'));

ALTER TABLE workshop
    ADD COLUMN text_length text CHECK (text_length IN ('short', 'normal', 'long')),
    ADD COLUMN text_style  text CHECK (text_style IN ('simple', 'normal', 'literary'));

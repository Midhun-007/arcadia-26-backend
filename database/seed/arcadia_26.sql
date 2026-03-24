-- Arcadia 2026 Seed Database (v1)

SET FOREIGN_KEY_CHECKS=0;
SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";

-- ========================================================
-- 1. STATIC DATA POPULATION
-- ========================================================

-- Table: elements
INSERT INTO `elements` (`id`, `created_at`, `updated_at`, `name`, `description`) VALUES
(1, NOW(), NOW(), 'gust', 'Aerial Minicons harnessing wind currents.'),
(2, NOW(), NOW(), 'geo', 'Earth-forged Minicons wielding rock and ground powers.'),
(3, NOW(), NOW(), 'psychic', 'Mind-powered Minicons with telekinesis.'),
(4, NOW(), NOW(), 'flame', 'Minicons fueled by fire and combustion.');
-- (5, NOW(), NOW(), 'aqua', 'Minicons commanding water and tides.');

-- Table : effects
INSERT INTO `effects` (`id`, `created_at`, `updated_at`, `name`, `description`) VALUES
(1, NOW(), NOW(), 'Suffocate', 'Deals 8 Damage per Turn'),
(2, NOW(), NOW(), 'Bind', 'Disables Passive Abilities'),
(3, NOW(), NOW(), 'Shatter', 'Attacks Deal 50% Damage.'),
(4, NOW(), NOW(), 'Confuse', '35% Chance to Deal 50% Damage to a Friendly Minicon'),
(5, NOW(), NOW(), 'Runes', 'Passive Abilities activate twice');


-- Table : lootboxes
INSERT INTO `lootboxes` (`id`, `created_at`, `updated_at`, `deleted_at`, `coins`) VALUES
(1, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 243),
(2, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 287),
(3, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 209),
(4, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 298),
(5, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 215),
(6, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 290),
(7, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 223),
(8, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 276),
(9, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 255),
(10, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 238),
(11, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 294),
(12, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 300),
(13, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 289),
(14, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 230),
(15, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 250),
(16, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 295),
(17, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 241),
(18, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 278),
(19, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 269),
(20, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 220),
(21, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 273),
(22, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 296),
(23, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 210),
(24, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 225),
(25, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 299),
(26, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 214),
(27, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 281),
(28, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 248),
(29, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 231),
(30, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 257),
(31, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 267),
(32, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 290),
(33, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 204),
(34, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 283),
(35, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 227),
(36, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 298),
(37, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 252),
(38, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 218),
(39, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 266),
(40, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 211),
(41, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 285),
(42, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 235),
(43, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 207),
(44, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 260),
(45, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 292),
(46, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 222),
(47, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 271),
(48, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 213),
(49, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 258),
(50, '1970-01-01 00:00:00', '2023-03-04 13:19:23.965', NULL, 300),
(51, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 278),
(52, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 245),
(53, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 290),
(54, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 212),
(55, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 299),
(56, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 223),
(57, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 276),
(58, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 208),
(59, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 284),
(60, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 231),
(61, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 267),
(62, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 255),
(63, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 292),
(64, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 240),
(65, '1970-01-01 00:00:00', '2023-03-04 13:19:23.962', NULL, 205);

-- Table: regions
INSERT INTO `regions` (`id`, `created_at`, `updated_at`, `name`, `description`, `catch_phrase`, `travel_message`) VALUES
(2, NOW(), NOW(), 'SHADOW', 'Trace the edges of Twilights embrace, where sculpted shadows beckon with silent allure. Whispers slither through unseen alleys where moonlight wanes, and silent shadows dance. In Velaris, eerie silences and sinister silhouettes trace your footsteps wherever you go.', 'Where silhouettes scream in silence ', 'Let darkness light your path.'),
(3, NOW(), NOW(), 'MIRROR', 'In The Fractals, moonlight spills on mirrored gardens, each blossom whispering echoes of a thousand dreams. Tread carefully, lest you become another lost soul trapped in the depths of its enchanting beauty.', 'Where reality bends to the whims of perception. ', 'Let every step unravel a kaleidoscope of secrets.'),
(4, NOW(), NOW(), 'CHAOS', 'Delve into the fractal labyrinth, where paths split at every step as order dissolves. Navigate what is corrupt as you experience the true meaning of chaos. In Helheim, when logic surrenders as you transverse the fractured landscape - embracing anarchy shall be your only option. ', 'Where chaos is the only order?', 'Let chaos be your compass.'),
(5, NOW(), NOW(), 'FROSTECHO', 'Unfurl the parchment, brittle as winters kiss. Ink, the hue of frozen twilight, maps a land whispered in legend. In Jotunheim, glaciers sculpt mountains, rivers lace the valleys like frozen veins, and echoes dance in silence, altering reality with whispers carrying songs of healing.', 'Where memories linger in icicles.', 'Let the whispers of the wind guide you.');

-- Table: avatars
INSERT INTO `avatars` (`id`, `created_at`, `updated_at`, `name`, `description`, `cost`, `image_link`) VALUES
(1, NOW(), NOW(), 'Adventurer', 'Adventurer is a brave and determined explorer driven by a thirst for knowledge and discovery.', 100, 'adventurer.webp'),
(2, NOW(), NOW(), 'Bandit', 'Bandit is stealthy and cunning, deeply connected to the art of thievery.', 100, 'bandit.webp'),
(3, NOW(), NOW(), 'Pirate', 'Pirate is a cunning and elusive voyager with a fierce reputation.', 100, 'pirate.webp'),
(4, NOW(), NOW(), 'Prince', 'Prince is a noble and regal pioneer, with a confident demeanour.', 100, 'prince.webp'),
(5, NOW(), NOW(), 'Robin', 'Robin is quirky and energetic, with an insatiable curiosity.', 100, 'robin.webp'),
(6, NOW(), NOW(), 'Santa', 'Santa is jolly and cheerful, with a heart full of holiday spirit.', 100, 'santa.webp'),
(7, NOW(), NOW(), 'Sheriff', 'Sheriff is a straight-laced, no-nonsense lawman.', 100, 'sheriff.webp'),
(8, NOW(), NOW(), 'Forager', 'Forager is resourceful and determined, with a keen eye for valuable items.', 100, 'forager.webp'),
(9, NOW(), NOW(), 'Villager', 'Villager is a brave and independent voyager.', 100, 'villager.webp');

-- Table: admins
INSERT INTO `admins` (`id`, `created_at`, `updated_at`, `username`, `password`) VALUES
(1, NOW(), NOW(), 'admin', '$2a$14$C2gAVxMWUcXivmScbaGRQ.NgVaQWUIujDcPYRnovuC94Xe5wQjtAa'),
(2, NOW(), NOW(), 'ThePasswordIs-password', '$2a$14$C2gAVxMWUcXivmScbaGRQ.NgVaQWUIujDcPYRnovuC94Xe5wQjtAa');

-- Table: abilities
INSERT INTO `abilities` (`id`, `created_at`, `updated_at`, `name`, `type`, `cost`, `text`) VALUES
(1, NOW(), NOW(), 'None', 'passive', 0, 'No ability.'),
(2, NOW(), NOW(), 'Cyclone Core', 'passive', 0, 'At Turn End : If you don’t attack this turn, Hurricanis Gains +1 Charge'),
(3, NOW(), NOW(), 'Wind Up Punch', 'basic', 2, 'Deals 15 Damage and Gains +1 Charge'),
(4, NOW(), NOW(), 'Tempest Breaker', 'advanced', 4, 'Consumes all Charges on Attack. Deals a Base Damage of 30 and +15 Damage per Extra Charge.'),
(5, NOW(), NOW(), 'Soothing Gale', 'passive', 0, 'On Any Death: Restore 5 Health to each of your Minicons'),
(6, NOW(), NOW(), 'Swift Strike', 'basic', 0, 'Deals 10 Damage.'),
(7, NOW(), NOW(), 'Suffocating Gust', 'advanced', 2, 'Deals 20 Damage and applies Suffocate to that Minicon.'),
(8, NOW(), NOW(), 'Stormage’s Beckoning', 'basic', 0, 'Summon a Stormlet'),
(9, NOW(), NOW(), 'Command Stormlets', 'advanced', 3, 'Deal 20 Damage to a Minicon. Direct all your Stormlets to attack a single Minicon.'),
(10, NOW(), NOW(), 'Cyclone Fury', 'elite', 2, 'Consumes all Stormlets and deals 8 Damage per Stormlet to all Minicons.'),
(11, NOW(), NOW(), 'Rumbling Sky', 'basic', 1, 'Deals 10 Damage'),
(12, NOW(), NOW(), 'StoneBind', 'basic', 1, 'Deal 10 Damage and applies the Bind Effect for 1 Turn'),
(13, NOW(), NOW(), 'Geode Shatter', 'advanced', 3, 'Deals 25 Damage, Applies the Shatter Effect and if the Enemy Minicon already has effects, extend each of those effects by 1 Turn.'),
(14, NOW(), NOW(), 'Runes of Judgement', 'elite', 1, 'Choose a Minicon and apply Runes for 1 Turn.'),
(15, NOW(), NOW(), 'Polarity Field', 'passive', 0, 'At Turn Start: Give Friendly Minicons below 10 Health +1 Shield.'),
(16, NOW(), NOW(), 'Magnetic Draw', 'basic', 1, 'Restore 10 Health and Draw 1 Card.'),
(17, NOW(), NOW(), 'Magnetic Flow', 'advanced', 2, 'Deals 10 Damage, Give a Friendly Minicon +1 Shield and +1 Charge. If that is a Geo Minicon, it gains an additional Charge.'),
(18, NOW(), NOW(), 'CrumbleBorn', 'passive', 0, 'Start Turn : If you control 0 Rubblettes, Summon 1 Rubblette.'),
(19, NOW(), NOW(), 'Rubble Aid', 'basic', 2, 'Heal 6 Health for Each Rubblette and RubblePaw in Play. Summon 1 Rubblette.'),
(20, NOW(), NOW(), 'Rise of the Earthborns', 'advanced', 4, 'Evolve all Rubblettes into RubblePaws.'),
(21, NOW(), NOW(), 'Pebble Poke', 'passive', 0, 'Deals 5 Damage to A Random Minicon at the end of each turn.'),
(22, NOW(), NOW(), 'Hardened Shell', 'passive', 0, 'Gets +1 Shield when it evolves from Rubblette.'),
(23, NOW(), NOW(), 'Stone Swipe', 'basic', 1, 'Deals 15 Damage'),
(24, NOW(), NOW(), 'Core Awakening', 'advanced', 3, 'Evolves into RubbleBeast with 55 Health.'),
(25, NOW(), NOW(), 'Psychic Flow', 'passive', 0, 'At Turn Start : Give +1 Charge to another random friendly Minicon.'),
(26, NOW(), NOW(), 'Disrupting Pulse', 'basic', 1, 'Applies Confuse to one enemy Minicon for 1 Turn. Choose a friendly Minicon and it gets +1 Charge.'),
(27, NOW(), NOW(), 'Thought Transfer', 'advanced', 3, 'Choose two friendly Minicons. Swap the Charges between them, If the latter is Psychic type, it gains +1 Charge.'),
(28, NOW(), NOW(), 'Mind’s Eye', 'passive', 0, 'At Turn End : If you have a full hand, increase hand size by 1.'),
(29, NOW(), NOW(), 'Thought Spark', 'basic', 1, 'Draw 1 Card and Deal 10 Damage to a Random Enemy Minicon'),
(30, NOW(), NOW(), 'Cognitive Surge', 'advanced', 4, 'Draw Cards until your hand is full.'),
(31, NOW(), NOW(), 'Focused Draw', 'passive', 0, 'On Card Draw (Action/Effect): Cerebrix gains +1 Charge. (Max 3 per turn)'),
(32, NOW(), NOW(), 'Psionic Lance', 'basic', 1, 'Deals 8 Damage to a Minicon.'),
(33, NOW(), NOW(), 'Hierophant’s Spell', 'advanced', 4, 'Deals 6 Damage for Each Card in Hand.');

-- Table: cards
INSERT INTO `cards` (`id`, `created_at`, `updated_at`, `name`, `rarity`, `type`, `description`, `image_link`, `max_count`) VALUES
(1, NOW(), NOW(), 'Hurricanis', 'common', 'minicon', 'A Ferocious Storm Minicon that breathes chaos. It is believed that Hurricanis sleeps only twice per year.', 'hurricanis.webp',5),
(2, NOW(), NOW(), 'Breezix', 'common', 'minicon', 'As quick and unpredictable as a summer breeze, Breezix dances through the battlefield, leaving foes gasping and allies refreshed in his wake.', 'breezix.webp',5),
(3, NOW(), NOW(), 'Stormage', 'rare', 'minicon', 'Stormage commands the skies, calling forth a tempest that batters foes while leaving chaos in its wake.', 'stormage.webp',5),
(4, NOW(), NOW(), 'Stormlet', 'common', 'minicon', 'A tiny fragment of the storm, eager to prove itself. Small in size, but loud enough to make the skies rumble.', 'stormlet.webp',5),
(5, NOW(), NOW(), 'Ruvalis', 'rare', 'minicon', 'An ancient Minicon shaped from the buried echoes of fallen empires. Ruvalis doesn’t move with time, time moves around him.', 'ruvalis.webp',5),
(6, NOW(), NOW(), 'Magnetide', 'common', 'minicon', 'A floating, ever-whirring core of magnetized stone and metal. Magnetide bends iron, redirects attacks, and subtly shifts the battlefield in favor of its allies, no matter their playstyle.', 'magnetide.webp',5),
(7, NOW(), NOW(), 'RubbleBeast', 'legendary', 'minicon', 'A lumbering mass of living stone held together by ancient magic. Each step shakes loose tiny Rubblettes that eagerly rush into battle.', 'rubblebeast.webp',5),
(8, NOW(), NOW(), 'Rubblelette', 'common', 'minicon', 'Tiny stones with huge enthusiasm. One is annoying. Many are trouble.', 'rubblelette.webp',5),
(9, NOW(), NOW(), 'RubblePaw', 'rare', 'minicon', 'A sturdier, semi-formed creature of stone. No longer just fragments, Rubblepaw moves with purpose, shielding its allies and charging headfirst into danger.', 'rubblepaw.webp',5),
(10, NOW(), NOW(), 'Psiwhisp', 'rare', 'minicon', 'A floating wisp of psychic energy that aids allies by subtly manipulating the flow of power on the battlefield.', 'psiwhisp.webp',5),
(11, NOW(), NOW(), 'Astrolis', 'common', 'minicon', 'A tiny psychic entity that feeds off energy, channeling it to accelerate its allies’ attacks and abilities.', 'astrolis.webp',5),
(12, NOW(), NOW(), 'Cerebrix', 'rare', 'minicon', 'A floating psychic orb that thrives on knowledge and momentum. Every card drawn fuels its rapid assaults on enemies.', 'cerebrix.webp',5),
-- (13, NOW(), NOW(), 'Tactical Draw', 'rare', 'strategy', 'Pick a Card from the First 4 Cards of your Deck. Shuffle your Deck', 'tactical_draw.webp',5),
(14, NOW(), NOW(), 'Countermind Gambit', 'common', 'strategy', 'Sacrifice 50% Health on a Minicon to reduce its Basic attack cost by 1.', 'countermind.webp',5),
(15, NOW(), NOW(), 'Mystic Exchange', 'legendary', 'strategy', 'Swap the leftmost card in your hand with a random card in the opponent’s hand.', 'mystic_exchange.webp',5),
(16, NOW(), NOW(), 'Pivot Formation', 'common', 'strategy', 'Convert each shield you have into +4 Damage next turn.', 'pivot.webp',5),
(17, NOW(), NOW(), 'Reconstruct Sequence', 'common', 'strategy', 'Discard 2 Cards to Draw 3 Cards', 'reconstruct.webp',5),
(18, NOW(), NOW(), 'False Initiative', 'rare', 'strategy', 'End your Turn Immediately. Can Attack 2 times next turn.', 'false_init.webp',5),
(19, NOW(), NOW(), 'Recharge Pulse', 'rare', 'strategy', 'Get +1 Charge on all Friendly Minicons. Cannot Attack this Turn.', 'recharge.webp',5),
(20, NOW(), NOW(), 'Momentum Siphon', 'rare', 'strategy', 'For Every Card you draw this turn, add +1 Charge to a Random Minicon.', 'momentum.webp',5),
(21, NOW(), NOW(), 'Dumpster Diving', 'legendary', 'strategy', 'Select a Non Minicon Card in your Opponent’s Discard Pile and play it', 'dumpster.webp',5),
-- (22, NOW(), NOW(), 'Premonition Grid', 'common', 'strategy', 'Look at your Next 3 Cards', 'premonition.webp',5),
(23, NOW(), NOW(), 'Turn-Skip Tether', 'common', 'strategy', 'End your Turn Immediately, gain +4 Charge on a Random Minicon Next Turn.', 'tether.webp',5),
-- (24, NOW(), NOW(), 'Time Split', 'rare', 'strategy', 'Discard a Support Card from your Hand, Trigger it at the start of your next 3 turns.', 'timesplit.webp',5),
(25, NOW(), NOW(), 'Gambler’s Sequence', 'common', 'strategy', 'Flip a Coin, If Heads Draw 3 Cards, If Tails Discard 1 Card.', 'gambler.webp',5),
(26, NOW(), NOW(), 'Astrological Drift', 'legendary', 'strategy', 'Shuffle your Hand into your Deck and Draw the Same Number of Cards.', 'astro_drift.webp',5),
-- (27, NOW(), NOW(), 'Overclock Surge', 'common', 'strategy', 'All Basic Attacks Costs 1 Less Charge this turn.', 'overclock.webp',5),
(28, NOW(), NOW(), 'Erosion Ritual', 'legendary', 'strategy', 'Sacrifice a Minicon and Fill your Board with Rubblettes.', 'pebbles.webp',5),
(29, NOW(), NOW(), 'Healing Wave', 'common', 'support', 'Restore 10 Health on a Minicon', 'heal_wave.webp',5),
(30, NOW(), NOW(), 'Vital Spark', 'rare', 'support', 'Restore 15 Health on a Minicon', 'vital_spark.webp',5),
(31, NOW(), NOW(), 'Shielding Barrier', 'common', 'support', 'Get +1 Shield on a Minicon', 'shield_barrier.webp',5),
(32, NOW(), NOW(), 'Charge Boost', 'common', 'support', 'Get +1 Charge on a Minicon', 'charge_boost.webp',5),
(33, NOW(), NOW(), 'Quick Draw', 'common', 'support', 'Draw a Card', 'quick_draw.webp',5),
(34, NOW(), NOW(), 'Quick Retreat', 'rare', 'support', 'Return a Minicon back to your Hand.', 'retreat.webp',5),
(35, NOW(), NOW(), 'Elemental Resonance', 'rare', 'support', 'Choose an element, All friendly Minicons of that element gain +1 Shield.', 'resonance.webp',5),
(36, NOW(), NOW(), 'Blessing from the Gods', 'rare', 'support', 'Remove all effects from a Minicon', 'blessing.webp',5),
(37, NOW(), NOW(), 'Brittle Force', 'common', 'support', 'Apply the Shatter Effect an Enemy Minicon for 1 Turn.', 'brittle.webp',5),
(38, NOW(), NOW(), 'Swirls in the Mind', 'rare', 'support', 'Apply the Confuse Effect to an Enemy Minicon for 2 Turns.', 'swirls.webp',5),
(39, NOW(), NOW(), 'Essence Breaker', 'common', 'support', 'Remove 1 Charge from an enemy Minicon.', 'essence.webp',5),
(40, NOW(), NOW(), 'Gentle Dispel', 'common', 'support', 'Remove a random effect from any Minicon.', 'dispel.webp',5),
(41, NOW(), NOW(), 'Twin Mend', 'common', 'support', 'Restore 8 Health to 2 Minicons', 'twin_mend.webp',5),
-- (42, NOW(), NOW(), 'Light Rewire', 'rare', 'support', 'Reset a Minicon’s Attack Cooldown', 'rewire.webp',5),
(43, NOW(), NOW(), 'Safety Net', 'legendary', 'support', 'If A Minicon is below 5 Health, Restore 25 Health on it.', 'safety.webp',5),
(44, NOW(), NOW(), 'Breath of the Sky', 'common', 'support', 'Restore 15 Health on a Gust Minicon', 'breath_sky.webp',5),
(45, NOW(), NOW(), 'Windward Guard', 'common', 'support', 'Get +2 Shield on a Gust Minicon', 'windward.webp',5),
(46, NOW(), NOW(), 'Eye of the Storm', 'common', 'support', 'Get +2 Charge on a Gust Minicon', 'eye_storm.webp',5),
(47, NOW(), NOW(), 'Breezix’s Whispers', 'rare', 'support', 'If you have 2 Active Gust Minicons, Draw 2 Cards.', 'whispers.webp',5),
(48, NOW(), NOW(), 'Call for Stormlet', 'common', 'support', 'Summon a Stormlet', 'call_for_stormlet.webp',5),
(49, NOW(), NOW(), 'Stoneheart Mend', 'common', 'support', 'Restore 15 Health on a Geo Minicon', 'stone_mend.webp',5),
(50, NOW(), NOW(), 'Earthly Defense', 'common', 'support', 'Get +2 Shield on a Geo Minicon', 'earth_def.webp',5),
(51, NOW(), NOW(), 'Ruvalis’ Runes', 'common', 'support', 'Get +2 Charge on a Geo Minicon', 'ruv_runes.webp',5),
(52, NOW(), NOW(), 'Magnetide’s Magnet', 'rare', 'support', 'If you have 2 Active Geo Minicons, Draw 2 Cards.', 'mag_mag.webp',5),
(53, NOW(), NOW(), 'Call for Rubblette', 'common', 'support', 'Summon a Rubblette', 'sum_rubble.webp',5),
(54, NOW(), NOW(), 'Mindward Revival', 'common', 'support', 'Restore 15 Health on a Psychic Minicon', 'mind_rev.webp',5),
(55, NOW(), NOW(), 'Psiwhisp’s Shroud', 'common', 'support', 'Get +2 Shield on a Psychic Minicon', 'psi_shr.webp',5),
(56, NOW(), NOW(), 'Mind Spark', 'common', 'support', 'Get +2 Charge on a Psychic Minicon', 'mind_spark.webp',5),
(57, NOW(), NOW(), 'Astrolis’ Insight', 'rare', 'support', 'If you have 2 Active Psychic Minicons, Draw 2 Cards.', 'insight.webp',5),
(58, NOW(), NOW(), 'Burning Rejuvenation', 'common', 'support', 'Restore 15 Health on a Flame Minicon', 'burn_rejuv.webp',5),
(59, NOW(), NOW(), 'Blazing Aegis', 'common', 'support', 'Get +2 Shield on a Flame Minicon', 'blaze_aegis.webp',5),
(60, NOW(), NOW(), 'Flame Surge', 'common', 'support', 'Get +2 Charge on a Flame Minicon', 'flame_surge.webp',5),
(61, NOW(), NOW(), 'Infernal Vision', 'rare', 'support', 'If you have 2 Active Flame Minicons, Draw 2 Cards.', 'inf_vis.webp',5);
-- Table: minicons
INSERT INTO `minicons` (`id`, `created_at`, `updated_at`, `card_id`, `health`, `element_id`, `passive_id`, `basic_id`, `advanced_id`, `elite_id`) VALUES
(1, NOW(), NOW(), 1,  95, 1, 2, 3, 4, 1),
(2, NOW(), NOW(), 2, 60, 1, 5, 6, 7, 1),
(3, NOW(), NOW(), 3, 80, 1, 1, 8, 9, 10),
(4, NOW(), NOW(), 4, 10, 1, 1, 11, 1, 1),
(5, NOW(), NOW(), 5, 100, 2, 1, 12, 13, 14),
(6, NOW(), NOW(), 6,  50, 2, 15, 16, 17, 1),
(7, NOW(), NOW(), 7, 95, 2, 18, 19, 20, 1),
(8, NOW(), NOW(), 8, 10, 2, 21, 1, 1, 1),
(9, NOW(), NOW(), 9, 25, 2, 22, 23, 24, 1),
(10, NOW(), NOW(), 10, 55, 3, 25, 26, 27, 1),
(11, NOW(), NOW(), 11, 60, 3, 28, 29, 30, 1),
(12, NOW(), NOW(), 12,  80, 3, 31, 32, 33, 1);

-- ========================================================
-- 3. USER PLAYERS & DECKS (Dynamic Data Seeding)
-- ========================================================

-- Users (Admin + 2 Real Users with current_deck_id set)
INSERT INTO `users` (`id`, `created_at`, `updated_at`, `last_login`, `username`, `email`, `name`, `coins`, `avatar_id`, `current_deck_id`, `trophies`, `xp`, `referral_code`, `is_banned`, `violations`, `form_filled`, `college`, `contact`) VALUES
(1, NOW(), NOW(), NOW(), 'admin', 'admin@arcadia.com', 'Admin User', 10000, 1, NULL, 100, 0, 'REFADMIN', 0, 0, 1, 'Arcadia', '1234567890'),
(2, NOW(), NOW(), NOW(), 'user1', 'user1@arcadia.com', 'User One', 5000, 2, 1, 100, 0, 'REFUSER1', 0, 0, 1, 'Arcadia', '1234567890'),
(3, NOW(), NOW(), NOW(), 'DM1', 'DM1@arcadia.com', 'Dungeon Master 1', 5000, 3, 2, 100, 0, 'REFDM1', 0, 0, 1, 'Arcadia', '1234567890'),
(4, NOW(), NOW(), NOW(), 'DM2', 'DM2@arcadia.com', 'Dungeon Master 2', 5000, 2, 2, 100, 0, 'REFDM2', 0, 0, 1, 'Arcadia', '1234567890'),
(5, NOW(), NOW(), NOW(), 'DM3', 'DM3@arcadia.com', 'Dungeon Master 3', 5000, 2, 1, 100, 0, 'REFDM3', 0, 0, 1, 'Arcadia', '1234567890'),
(6, NOW(), NOW(), NOW(), 'DM4', 'DM4@arcadia.com', 'Dungeon Master 4', 5000, 2, 2, 100, 0, 'REFDM4', 0, 0, 1, 'Arcadia', '1234567890'),
(7, NOW(), NOW(), NOW(), 'DM5', 'DM5@arcadia.com', 'Dungeon Master 5', 5000, 2, 1, 100, 0, 'REFDM5', 0, 0, 1, 'Arcadia', '1234567890'),
(8, NOW(), NOW(), NOW(), 'DM6', 'DM6@arcadia.com', 'Dungeon Master 6', 5000, 2, 2, 100, 0, 'REFDM6', 0, 0, 1, 'Arcadia', '1234567890'),
(9, NOW(), NOW(), NOW(), 'DM7', 'DM7@arcadia.com', 'Dungeon Master 7', 5000, 2, 1, 100, 0, 'REFDM7', 0, 0, 1, 'Arcadia', '1234567890'),
(10, NOW(), NOW(), NOW(), 'DM8', 'DM8@arcadia.com', 'Dungeon Master 8', 5000, 2, 1, 100, 0, 'REFDM8', 0, 0, 1, 'Arcadia', '1234567890');

-- Decks (1 for each user)
INSERT INTO `decks` (`created_at`, `updated_at`, `player_id`, `deck_name`) VALUES
(NOW(), NOW(), 2, 'Starter Deck'),
(NOW(), NOW(), 3, 'Advanced Deck');


-- Deck Content (Psychic/Strategy Deck - 30 Cards)
-- Applied to Deck 1 (User1)
INSERT INTO `deck_cards` (`created_at`, `updated_at`, `deck_id`, `card_id`, `quantity`) VALUES
(NOW(), NOW(), 1, 5, 1),
(NOW(), NOW(), 1, 10, 1),
(NOW(), NOW(), 1, 12, 1),
(NOW(), NOW(), 1, 11, 1),
(NOW(), NOW(), 1, 20, 2),
(NOW(), NOW(), 1, 21, 2),
(NOW(), NOW(), 1, 25, 2),
(NOW(), NOW(), 1, 17, 2),
(NOW(), NOW(), 1, 57, 4),
(NOW(), NOW(), 1, 33, 2),
(NOW(), NOW(), 1, 56, 3),
(NOW(), NOW(), 1, 35, 3),
(NOW(), NOW(), 1, 54, 3),
(NOW(), NOW(), 1, 26, 2),
(NOW(), NOW(), 1, 1, 1);

-- Applied to Deck 2 (User2)
INSERT INTO `deck_cards` (`created_at`, `updated_at`, `deck_id`, `card_id`, `quantity`) VALUES
(NOW(), NOW(), 2, 5, 1),
(NOW(), NOW(), 2, 10, 1),
(NOW(), NOW(), 2, 12, 1),
(NOW(), NOW(), 2, 11, 1),
(NOW(), NOW(), 2, 20, 2),
(NOW(), NOW(), 2, 21, 2),
(NOW(), NOW(), 2, 25, 2),
(NOW(), NOW(), 2, 17, 2),
(NOW(), NOW(), 2, 57, 4),
(NOW(), NOW(), 2, 33, 2),
(NOW(), NOW(), 2, 56, 3),
(NOW(), NOW(), 2, 35, 3),
(NOW(), NOW(), 2, 54, 3),
(NOW(), NOW(), 2, 26, 2),
(NOW(), NOW(), 2, 1, 1);

-- Owned Cards
-- User 1
INSERT INTO `owned_cards` (`created_at`, `updated_at`, `player_id`, `card_id`, `quantity`) VALUES
(NOW(), NOW(), 2, 5, 1),
(NOW(), NOW(), 2, 10, 1),
(NOW(), NOW(), 2, 12, 1),
(NOW(), NOW(), 2, 11, 1),
(NOW(), NOW(), 2, 20, 2),
(NOW(), NOW(), 2, 21, 2),
(NOW(), NOW(), 2, 25, 2),
(NOW(), NOW(), 2, 17, 2),
(NOW(), NOW(), 2, 57, 4),
(NOW(), NOW(), 2, 33, 2),
(NOW(), NOW(), 2, 56, 3),
(NOW(), NOW(), 2, 35, 3),
(NOW(), NOW(), 2, 54, 3),
(NOW(), NOW(), 2, 26, 2),
(NOW(), NOW(), 2, 1, 1);

-- User 2
INSERT INTO `owned_cards` (`created_at`, `updated_at`, `player_id`, `card_id`, `quantity`) VALUES
(NOW(), NOW(), 3, 5, 1),
(NOW(), NOW(), 3, 10, 1),
(NOW(), NOW(), 3, 12, 1),
(NOW(), NOW(), 3, 11, 1),
(NOW(), NOW(), 3, 20, 2),
(NOW(), NOW(), 3, 21, 2),
(NOW(), NOW(), 3, 25, 2),
(NOW(), NOW(), 3, 17, 2),
(NOW(), NOW(), 3, 57, 4),
(NOW(), NOW(), 3, 33, 2),
(NOW(), NOW(), 3, 56, 3),
(NOW(), NOW(), 3, 35, 3),
(NOW(), NOW(), 3, 54, 3),
(NOW(), NOW(), 3, 26, 2),
(NOW(), NOW(), 3, 1, 1);

-- ========================================================
-- 4. UNPOPULATED TABLES (Comments)
-- ========================================================

-- `constants`        : Empty (Game settings not yet defined)
-- constants to check chat
INSERT INTO constants (name, value)
VALUES
  ('default_trophy_count', 100),
  ('daily_login_bonus', 500)
ON DUPLICATE KEY UPDATE value = value;



-- `battle_details`   : Empty (No matches played)
-- `dungeons`         : Empty (No active dungeons)
-- `dungeon_masters`  : Empty (No PVE masters set)

SET FOREIGN_KEY_CHECKS=1;
COMMIT;

-- Table: dungeon masters

INSERT INTO `dungeon_masters` (`dungeon_id`, `user_id`, `reward_card_id`) VALUES
(1, 3, 3),
(2, 4, 5),
(3, 5, 7),
(4, 6, 10),
(5, 7, 12);
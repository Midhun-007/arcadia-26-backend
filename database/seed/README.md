# Database Seeding

Populates the database with data from the seeds directory.

### Generation:
##### Any of the Below:
* USE PMA (export->custom. Only data not structure. Select `Disable foreign key checks`)
* create_mysql_dump.sh

### Prod vs Dev:

* **Prod Seeds** = `elements`, `attacks`, `regions`, `avatars`, `admins`, `lootboxes`, `constants`, `cards`, `minicons`
* **Dev Seeds** = **Prod Seeds** + `users`, `decks`, `deck_cards`, `owned_cards`, `battle_details`, `dungeons`, `dungeon_masters`

##### Validate Foreign Key Integrity of seeds in this order: 
1. `elements`
2. `attacks`
3. `regions`
4. `avatars`
5. `admins`
6. `lootboxes`
7. `constants`
8. `cards`
9. `users`
10. `minicons`
11. `decks`
12. `deck_cards`
13. `owned_cards`
14. `battle_details`
15. `dungeons`
16. `dungeon_masters`
# Modifications du projet Ads API

## 1. Correction de la lecture d'une annonce

**Problème :** `GET /ads/{id}` répondait toujours 404, car le code cherchait toujours l'annonce numéro 0.

**Solution :** le code utilise maintenant le bon identifiant. Les tests ont aussi été corrigés, car ils ne voyaient pas ce bug.

## 2. Suppression d'une annonce

**Ajout :** `DELETE /ads/{id}`

Il faut être authentifié, et on peut supprimer seulement ses propres annonces.

| Situation | Réponse |
|---|---|
| Annonce supprimée | 204 |
| Identifiant invalide | 400 |
| Pas authentifié | 401 |
| Annonce d'un autre utilisateur | 403 |
| Annonce inexistante | 404 |

## 3. Ajout du nom d'utilisateur

**Ajout :** `GET /ads/{id}` renvoie aussi `username`, le pseudo du propriétaire.

Ce pseudo vient du service `users-api`. Si ce service est en panne, l'annonce s'affiche quand même, sans le pseudo.

## 4. Nouveau champ `price`

**Changement :** le prix est maintenant disponible en euros, dans le champ `price`.

```json
{
  "price": 19.99,
  "price_cents": 1999
}
```

L'ancien champ `price_cents` fonctionne encore, pour ne pas casser les applications web et mobile existantes. Il pourra être supprimé quand elles utiliseront toutes `price`.

Si une création contient les deux champs avec des montants différents, l'API répond 400.

Dans la base, le prix reste enregistré en centimes, pour éviter les erreurs d'arrondi.

## 5. Correction des doublons de l'import

**Problème :** si l'import échouait au milieu, une partie des annonces était déjà enregistrée. En relançant l'import, elles apparaissaient en double.

**Solution :** toutes les annonces sont enregistrées, ou aucune. On peut donc relancer un import qui a échoué.

**Limite :** si l'import réussit mais que la connexion coupe avant la réponse, le relancer peut encore créer des doublons.

## 6. Limite de 5 annonces par 24 heures

**Ajout :** un utilisateur peut créer 5 annonces au maximum sur 24 heures avec `POST /ads`. Ensuite, l'API répond 429.

- Les annonces importées ne comptent pas.
- Supprimer une annonce ne redonne pas une place.
- La limite est respectée même si plusieurs requêtes arrivent en même temps.

Cette limite utilise une nouvelle table, `ad_publications`.

## Tests

Les tests existants ont été corrigés et de nouveaux tests ont été ajoutés.

```bash
go test ./...
```

Un workflow GitHub (`.github/workflows/ci.yml`) lance aussi les tests à chaque push sur `main` et à chaque pull request.

## Lancer le projet

```bash
docker compose up -d --build
```

L'API est disponible sur `http://localhost:8080`.

Si votre base de données existait déjà avant ces modifications, créez la nouvelle table avec cette commande, une seule fois :

```bash
docker compose exec ads-database psql -U ads -d ads -f /docker-entrypoint-initdb.d/003_create_ad_publications.sql
```

## Améliorations possibles

Ces points ne sont pas encore faits :

- afficher les annonces page par page dans `GET /ads` ;
- ajouter des index dans la base pour accélérer les recherches ;
- garder une trace des erreurs 500 dans les logs ;
- refuser les titres vides et les prix négatifs.

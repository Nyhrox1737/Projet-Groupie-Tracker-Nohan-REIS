# Projet Valorant API Go

C'est un petit site en Go qui permet de voir les agents, les maps et les armes de Valorant. J'ai aussi ajouté un système de favoris qui se sauvegarde dans un fichier JSON.

## Comment lancer le projet
1. Aller dans le dossier `src`
2. Lancer la commande : `go run main.go`
3. Ouvrir le navigateur sur : `http://localhost:8080`

## Les pages du site
- `/agents/list` : Voir tous les agents
- `/maps/list` : Voir toutes les maps
- `/weapons/list` : Voir toutes les armes
- `/weapons/filter` : Filtrer les armes par prix ou dégâts
- `/favorites/list` : Voir ses favoris
- `/about` : Documentation des principes REST et gestion de projet

## API utilisée
J'utilise l'API de https://valorant-api.com/ pour récupérer toutes les données du jeu.
Endpoints :
- /v1/agents
- /v1/maps
- /v1/weapons

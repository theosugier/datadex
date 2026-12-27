# DataDex

## Présentation

DataDex est un projet individuel réalisé à Ynov en Bachelor Informatique première année

C'est un site web développé en Go qui permet de retrouver des fuites de données connues c'est-à-dire des sites qui ont été piratés et dont les données des utilisateurs ont été publiées comme les emails les mots de passe ou les numéros de téléphone

Les données sont récupérées avec l'API publique Have I Been Pwned

Pour chaque fuite on peut voir son nom son domaine sa date le nombre de comptes touchés et les types de données qui ont été exposées

Fonctionnalités :

- Rechercher une fuite par son nom ou son domaine
- Filtrer les fuites par année par type de données et par statut de vérification
- Pagination avec le choix du nombre d'éléments par page en cours
- Liste de favoris enregistrée dans un fichier JSON en cours

La recherche les filtres la pagination et les favoris sont développés directement en Go sans utiliser les fonctions de l'API

## Installation et lancement

### Prérequis

- Go 1.27 ou plus récent
- Git
- Une connexion internet car le site utilise l'API Have I Been Pwned

Aucune clé API n'est nécessaire

### Installation

Il faut d'abord cloner le dépôt avec les commandes suivantes

    git clone https://github.com/theosugier/datadex.git
    cd datadex

### Lancement

Pour lancer le site il faut utiliser cette commande

    go run .

Ensuite il suffit d'ouvrir http://localhost:8080 dans un navigateur

Pour arrêter le serveur il faut faire Ctrl+C dans le terminal

## Routes

- GET / : page d'accueil avec la présentation du site
- GET /breaches : affiche toutes les fuites avec les filtres
- GET /breaches/{Name} : affiche les détails d'une fuite par exemple /breaches/Adobe
- GET /search : permet de rechercher une fuite par son nom ou son domaine par exemple /search?nom=adobe
- GET /about : page à propos du projet et FAQ
- GET /static/ : contient les fichiers statiques comme le CSS et les images
- Toute autre adresse affiche une erreur 404

Paramètres de la route /breaches :

- annee : permet de garder seulement les fuites de l'année choisie par exemple annee=2019
- type : permet de garder les fuites qui contiennent le type de données choisi par exemple type=Passwords
- verif : si la valeur est on alors seules les fuites vérifiées sont affichées

## API utilisée et Endpoints

API utilisée : Have I Been Pwned version 3

https://haveibeenpwned.com/API/v3

Les endpoints utilisés sont :

- GET /breaches : récupère la liste de toutes les fuites connues
- GET /breach/{name} : récupère les détails d'une fuite avec son nom
- GET /dataclasses : récupère la liste des types de données qui peuvent être exposés comme Email addresses ou Passwords

Ces trois endpoints sont gratuits et ne demandent pas de clé API

Chaque requête envoie aussi un User-Agent car c'est obligatoire pour utiliser l'API

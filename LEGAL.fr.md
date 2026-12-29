<!-- source: LEGAL.md | locale: fr | updated: 2026-12-29 -->
# Notes juridiques et de conformité

> Cette traduction est fournie à titre indicatif. En cas de divergence, le texte original chinois fait foi.

> Langues : [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · Français · [Español](LEGAL.es.md) · [Português](LEGAL.pt.md) · [Türkçe](LEGAL.tr.md) · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> Ce document explique la licence de TERVION, la politique d'utilisation commerciale, les obligations des tiers et les points de conformité que les utilisateurs doivent surveiller dans leurs propres juridictions.
>
> **Ce document ne constitue pas un avis juridique.** La conformité dépend de votre région de déploiement, de vos clients et de votre modèle opérationnel ; consultez un avocat local qualifié.
>
> *Cette traduction est fournie pour plus de commodité. Si elle diffère de l'original chinois, la version chinoise prévaut.*

## 1. Licence du projet

TERVION est publié sous la **MIT + No Capture License (MITNC-1.1)** (source-available, pas open source OSI) ; voir [LICENSE](./LICENSE) pour le texte intégral.

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

La licence accorde des droits de type MIT pour utiliser, copier, modifier, fusionner, publier, distribuer, sous-licencier et vendre à tous, sauf aux Parties Exclues. Une Partie Exclue est une entité qui entraîne ou fait entraîner un modèle d'IA généraliste ou de base sur des œuvres tierces accessibles au public et impose à ce modèle une « restriction de recherche asymétrique » (Asymmetric Research Restriction) ou un « filtrage VIP asymétrique » (Asymmetric VIP Gating) (y compris son groupe contrôlé, le personnel agissant pour elle et les intermédiaires hébergeant ou distribuant le modèle restreint dans la mesure couverte). Aucun droit d'auteur, de brevet ou autre n'est accordé aux Parties Exclues, et tous les droits d'exploration de textes et de données sont expressément réservés ; les droits sont automatiquement rétablis pour l'avenir après 30 jours consécutifs de correction publiquement vérifiable.
## 2. Utilisation commerciale et hébergement commercial : explicitement autorisé

**Toute personne ou organisation peut utiliser TERVION à des fins commerciales, notamment :**

- auto-hébergement et déploiement interne ;
- services payants de proxy / nœuds ;
- SaaS, hébergement, infogérance et intégration système pour tiers ;
- modification, personnalisation et distribution (y compris avec du matériel ou dans une solution globale).

**À l'exception des Parties Exclues, aucune autorisation supplémentaire ni frais de licence ne sont requis.**

Les conditions de MITNC-1.1 s'appliquent :

- Les redistributions et œuvres dérivées (y compris les jeux de données, benchmarks et poids ajustés dérivés du projet) doivent conserver l'avis de droit d'auteur, le texte intégral de la licence (y compris les sections 1 et 2) et l'identifiant SPDX ; aucune licence ne peut être transmise aux Parties Exclues.
- Les composants tiers (voir section 3) restent sous leurs propres licences et ne sont pas affectés par l'exclusion.
- Aucun droit n'est accordé aux Parties Exclues et tous les droits d'extraction de texte et de données sont réservés.
## 3. Composants tiers et redistribution

Les principaux composants tiers et leurs licences sont répertoriés dans [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.fr.md).

Remarques spéciales :

- L'arbre de dépendances actuel ne lie ni `github.com/sagernet/sing` ni `sing-shadowsocks`. La seule dépendance source à copyleft fort est `github.com/juju/ratelimit` (LGPL-3.0 avec exception de liaison statique) ; lors de la distribution de binaires, conservez ses mentions de licence et un moyen d'accéder à la source.
- Au moment de l'exécution, le panneau peut télécharger ou appeler des programmes autonomes tels que Xray-core, sing-box et Caddy. Ceux-ci ne sont **pas distribués dans ce référentiel**, mais si vous les expédiez avec vos livrables vous devez respecter leurs licences (notamment GPL-3.0 de sing-box : fournir sa source correspondante). Hysteria2 et TUIC sont des protocoles portés par sing-box, et non des binaires autonomes.
- Les données GeoIP/GeoSite groupées (GeoLite2, `geoip.dat`, `geosite.dat`) sont soumises à leurs propres licences de données ; vérifier les termes avant utilisation commerciale.

## 4. Conformité régionale et responsabilité des utilisateurs

TERVION est un **logiciel à usage général** : il ne fournit aucun service proxy ou réseau, ne fournit aucun nœud, bande passante ou informations d'identification et ne perçoit aucun frais. Les opérations relèvent de la responsabilité du déployeur.

Les déployeurs/opérateurs doivent déterminer si leur entreprise nécessite des licences, des dépôts ou des évaluations de sécurité dans leur juridiction, y compris, mais sans s'y limiter :

- **Chine continentale** : licences commerciales de télécommunications à valeur ajoutée (ICP/IDC/ISP, etc.), dépôt ICP, MLPS, évaluation de la sécurité du transfert de données transfrontalier et obligations en vertu de la loi sur la cybersécurité, de la loi sur la sécurité des données et de la loi sur la protection des informations personnelles. N'utilisez pas ce logiciel à des fins qui violent les lois locales.
- **UE/Royaume-Uni** : RGPD/RGPD du Royaume-Uni, ePrivacy, obligations du processeur/contrôleur du Digital Services Act (DSA), conformité en matière de journalisation et de cookies.
- **États-Unis** : lois des États sur la confidentialité, contrôles des exportations par chiffrement (EAR) et contrôle des sanctions.
- **Autres régions** : télécommunications locales, communications cryptées, gestion de contenu, localisation des données et règles de protection des consommateurs.

Les utilisateurs s'engagent à ne pas utiliser ce logiciel pour :

- Activités qui violent la loi applicable ou les règles de contrôle/sanctions à l’exportation ;
- Violer la propriété intellectuelle, la vie privée ou d'autres droits légaux ;
- Distribution de contenu illégal, attaques de réseau, fraude ou autres activités criminelles.

**Toute responsabilité légale découlant de l'utilisation ou de la mauvaise utilisation de ce logiciel incombe à l'utilisateur.**

## 5. Protection des données et confidentialité

Le panneau peut stocker des comptes, des coordonnées, des commandes, des rappels de paiement, des abonnements, des statistiques de trafic et des journaux de connexion/opération. En tant que sous-traitant/contrôleur, l’opérateur doit :

- Fournir aux utilisateurs une politique de confidentialité et obtenir le consentement nécessaire ;
- Suivre la minimisation des données et définir des périodes de conservation raisonnables pour les journaux et les statistiques (le projet fournit des politiques de nettoyage des journaux que les opérateurs doivent configurer) ;
- Demandes d’assistance pour accéder, corriger et supprimer des informations personnelles ;
- Appliquer le contrôle d'accès et le cryptage aux bases de données, aux sauvegardes, aux clés privées de certificat et aux informations d'identification de paiement ;
- Effectuez des évaluations du transfert de données transfrontalier lors du déploiement au-delà des frontières.

## 6. Avis de non-responsabilité

Ce logiciel est fourni « tel quel » sous MITNC-1.1, sans aucune garantie expresse ou implicite, y compris la qualité marchande, l'adéquation à un usage particulier et la non-contrefaçon. Le détenteur du copyright n'est pas responsable des dommages directs, indirects, accessoires ou consécutifs résultant de l'utilisation de ce logiciel.
## 7. Contacter

- Projet : <https://github.com/qist/tervion>
- Questions de licence commerciale/conformité : utilisez les problèmes du projet ou les coordonnées publiées sur la page du référentiel.

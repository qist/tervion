<!-- source: README.md | locale: fr | updated: 2026-12-29 -->
# TERVION

> Langues : [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · Français · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Panneau des opérations du service proxy (Panel + Agent + portail client) : gérez les nœuds et les agents, la livraison entrante et par abonnement, les plans/commandes/paiements, l'émission de certificats, la comptabilité du trafic et la limitation des tarifs à partir d'un seul endroit.

## Documentation

- [docs/README.fr.md](./docs/README.fr.md) — index de la documentation
- [docs/USER-GUIDE.fr.md](./docs/USER-GUIDE.fr.md) — guide d'installation et d'utilisation
- [docs/node-tuning.fr.md](./docs/node-tuning.fr.md) — réglage du noyau et durcissement
- Les documents de développement et d'architecture sont internes et ne sont pas distribués avec ce référentiel

## Licence

Ce projet est publié sous la **MIT + No Capture License (MITNC-1.1)** (source-available, pas open source OSI) ; voir [LICENSE](./LICENSE) pour le texte intégral.

```
Copyright (c) 2026 qist
```

### Utilisation commerciale et hébergement commercial

**Toute personne ou organisation peut utiliser ce projet à des fins commerciales, y compris l'auto-hébergement, les services payants, le SaaS / hébergement / infogérance, ainsi que la modification ou la redistribution, sans autorisation supplémentaire ni frais de licence, à l'exception des parties exclues décrites ci-dessous.**

Points clés de MITNC-1.1 :

- Des droits de type MIT pour utiliser, copier, modifier, fusionner, publier, distribuer, sous-licencier et vendre sont accordés à tous, sauf aux Parties Exclues. Une Partie Exclue est une entité qui entraîne ou fait entraîner un modèle d'IA généraliste ou de base sur des œuvres tierces accessibles au public et impose à ce modèle une « restriction de recherche asymétrique » (Asymmetric Research Restriction) ou un « filtrage VIP asymétrique » (Asymmetric VIP Gating) (y compris son groupe contrôlé, le personnel agissant pour elle et les intermédiaires hébergeant ou distribuant le modèle restreint dans la mesure couverte) ; les droits sont rétablis pour l'avenir après 30 jours consécutifs de correction.
- Les redistributions et œuvres dérivées (y compris les jeux de données, benchmarks et poids ajustés dérivés du projet) doivent conserver l'avis de droit d'auteur, le texte intégral de la licence (y compris les sections 1 et 2) et l'identifiant SPDX ; aucune licence ne peut être transmise aux Parties Exclues ; les droits d'exploration de textes et de données sont expressément réservés.
- Les composants tiers (dont `juju/ratelimit` sous LGPL-3.0, xray-core sous MPL-2.0 et le binaire autonome `sing-box`) restent sous leurs propres licences et ne sont pas affectés par l'exclusion (voir [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Pour les détails complets et les notes de conformité régionale, voir :

- [LEGAL.fr.md](./LEGAL.fr.md) — notes juridiques et de conformité
- [THIRD_PARTY_LICENSES.fr.md](./THIRD_PARTY_LICENSES.fr.md) — composants et licences tiers
> Remarque : l'arbre de dépendances actuel ne contient pas `sing` / `sing-shadowsocks`. Le programme `sing-box` distribué séparément est sous GPL-3.0 ou version ultérieure ; si vous l'expédiez, fournissez sa source correspondante (voir [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

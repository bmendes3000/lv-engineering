# Demo: monorepo Go com go.work

Workspace com 3 serviços (`api`, `payout`, `reconciliacao`), cada um seu
módulo e seu binário, compartilhando o pacote `ledger`.

Medido em 17/12/2026 (Go 1.25.5):
- Build limpo (cache vazio) dos 3 serviços: 11,5 s
- Build sem mudança (cache quente): 0,23 s (~50x mais rápido)
- Mudança só na `api`: recompila 1 pacote, 0,24 s
- Mudança no `ledger`: recompila 4 pacotes (ledger + 3 serviços), 0,40 s

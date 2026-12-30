#!/usr/bin/env bash
# Domain-leak gate for panelkit.
#
# panelkit is a domain-neutral admin/CRUD runtime. Vocabulary from any one
# consumer application (hospital, shop, fleet, ...) must never hard-code its
# way into the core package, its tests, examples or docs. This check turns
# that architectural rule into a failing build.
#
# The banned list below is illustrative for the current stress-test consumer;
# extend it when a new consumer-specific term appears. The script itself is
# intentionally not scanned (it is a .sh file and owns the vocabulary list).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

PATTERN='\b(simrs|pasien|patient|bpjs|satusehat|fefo|dpjp|triage|triase|icd10|icd9|bangsal|cppt|apotek|no_rm|sep_number)\b'

MATCHES="$(grep -rnEi "$PATTERN" \
  --include='*.go' \
  --include='*.ts' \
  --include='*.tsx' \
  --include='*.md' \
  --exclude-dir=.git \
  --exclude-dir=vendor \
  --exclude-dir=node_modules \
  . || true)"

if [[ -n "$MATCHES" ]]; then
  echo "GAGAL: Kosakata domain aplikasi konsumen bocor ke core panelkit."
  echo "Pindahkan aturan spesifik ke host, atau generalisasikan sebagai primitive/hook."
  echo
  echo "$MATCHES"
  exit 1
fi

echo "domain-leak gate: bersih"

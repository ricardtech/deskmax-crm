package migrations

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestListMigrationsEmbutidas(t *testing.T) {
	t.Parallel()

	list, err := List()
	if err != nil {
		t.Fatalf("List() erro inesperado: %v", err)
	}
	if len(list) != 5 {
		t.Fatalf("len(List()) = %d, esperado 5", len(list))
	}

	expected := []struct {
		version string
		name    string
		marker  string
	}{
		{version: "0000", name: "common_masque", marker: `CREATE TABLE "tenants"`},
		{version: "0001", name: "demonic_prowler", marker: `CREATE TABLE "flows"`},
		{version: "0002", name: "auth_sessions", marker: `CREATE TABLE "auth_sessions"`},
		{version: "0003", name: "quick_replies_and_rls", marker: `ENABLE ROW LEVEL SECURITY`},
		{version: "0004", name: "iptv_crm_modules", marker: `CREATE TABLE IF NOT EXISTS "products"`},
	}
	for i, exp := range expected {
		m := list[i]
		if m.Version != exp.version || m.Name != exp.name {
			t.Errorf("migration[%d] = %s_%s, esperado %s_%s", i, m.Version, m.Name, exp.version, exp.name)
		}
		sum := sha256.Sum256([]byte(m.SQL))
		if m.Checksum != hex.EncodeToString(sum[:]) {
			t.Errorf("checksum de %s_%s não corresponde ao SHA-256 do SQL", m.Version, m.Name)
		}
		if len(m.Statements) == 0 {
			t.Errorf("migration %s_%s sem statements", m.Version, m.Name)
		}
		if !strings.Contains(m.SQL, exp.marker) {
			t.Errorf("migration %s_%s não contém %q", m.Version, m.Name, exp.marker)
		}
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].Version >= list[i].Version {
			t.Errorf("migrations fora de ordem: %s antes de %s", list[i-1].Version, list[i].Version)
		}
	}
}

func TestSplitStatements(t *testing.T) {
	t.Parallel()

	got := splitStatements("SELECT 1;\n--> statement-breakpoint\n\nSELECT 2;\n--> statement-breakpoint\n")
	if len(got) != 2 {
		t.Fatalf("len = %d, esperado 2: %#v", len(got), got)
	}
	if got[0] != "SELECT 1;" || got[1] != "SELECT 2;" {
		t.Errorf("statements = %#v", got)
	}
}

func TestFileNamePattern(t *testing.T) {
	t.Parallel()

	valid := []string{"0000_common_masque.sql", "0001_demonic_prowler.sql", "0042_add_rls_policies.sql"}
	for _, name := range valid {
		if fileNamePattern.FindStringSubmatch(name) == nil {
			t.Errorf("nome válido rejeitado: %q", name)
		}
	}
	invalid := []string{"1_curto.sql", "0000_Maiusculo.sql", "0000_sem_extensao", "0000_com-hifen.sql", "0000.sql"}
	for _, name := range invalid {
		if fileNamePattern.FindStringSubmatch(name) != nil {
			t.Errorf("nome inválido aceito: %q", name)
		}
	}
}

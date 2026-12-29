package clipboard

import "testing"

func TestDarwinWrite(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	stub(t, dir, "pbcopy")
	checkCopy(t, "")
}

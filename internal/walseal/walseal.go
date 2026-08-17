package walseal
import ("fmt"; "os"; "path/filepath"; "sync/atomic")
var segID atomic.Uint64
func Seal(dir string, data []byte) (string, error) {
	id := segID.Add(1)
	name := fmt.Sprintf("seg-%06d.log", id)
	p := filepath.Join(dir, name)
	return p, os.WriteFile(p, data, 0644)
}
func List(dir string) ([]string, error) { return filepath.Glob(filepath.Join(dir, "seg-*.log")) }

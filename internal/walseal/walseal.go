package walseal
import ("os"; "path/filepath")
func Seal(dir string, data []byte) (string, error) {
	p := filepath.Join(dir, "seg.log")
	return p, os.WriteFile(p, data, 0644)
}
func List(dir string) ([]string, error) { return filepath.Glob(filepath.Join(dir, "seg.log")) }

package configs

type Configs interface {
	LoadConfig(path string) error
}

func ReadConfig[T Configs](target T, path string) error {
	err := target.LoadConfig(path)
	if err != nil {
		return err
	}
	return nil

}

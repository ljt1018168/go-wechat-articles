// 1) 给密钥一个"打不出来"的类型
type Secret string

func (s Secret) String() string          { return redacted }
func (s Secret) GoString() string        { return redacted }
func (s Secret) LogValue() slog.Value    { return slog.StringValue(redacted) }
func (s Secret) MarshalJSON() ([]byte, error) { return json.Marshal(redacted) }

// 唯一出口，故意起个难看的名字，方便 review 时 grep
func (s Secret) Reveal() string { return string(s) }

// 2) 调子进程时给白名单，不要继承全部 env
cmd := exec.Command("ffmpeg", args...)
cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "LANG=" + os.Getenv("LANG")}

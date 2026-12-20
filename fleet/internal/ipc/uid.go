package ipc

import "os"

func currentUID() int { return os.Getuid() }

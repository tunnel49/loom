package act

// SetHookGoCache lets the tests of package act_test share a build cache for the hook.
func SetHookGoCache(dir string) { hookGoCache = dir }

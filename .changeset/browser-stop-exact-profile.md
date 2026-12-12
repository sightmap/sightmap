---
"@sightmap/sightmap": patch
---

`sightmap browser stop` only stops the browser whose `--user-data-dir` is exactly the session's profile. It used to match the profile path as a substring of every process's command line, so stopping a session on `~/.sightmap/profiles/todo` also killed one on `~/.sightmap/profiles/todo-next`, and a profile path containing regex characters could match unrelated processes.

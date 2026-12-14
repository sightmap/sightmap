---
"@sightmap/sightmap": patch
---

`sightmap browser stop` only stops the browser whose `--user-data-dir` is exactly the session's profile. It used to match the profile path as a substring of every process's command line, so stopping a session on `~/.sightmap/profiles/todo` also killed one on `~/.sightmap/profiles/todo-next`, and a profile path containing regex characters could match unrelated processes.

On Linux and macOS it reads each process's real argument list, so a profile path with a space in it (`/tmp/todo next`) is also told apart from a shorter one (`/tmp/todo`).

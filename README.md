# Puller

I always forget to do a `git pull` when I start working on a repo that other people work on. Or I do work on one computer and forget to pull my changes on another computer. This *should* help me. 

This script is intended to be ran as a cron job otherwise it's kind of useless.

## Prepare for pulling

1. `cd /path/to/puller/ || go build`
2. `crontab -e`
3. Schedule script to run however oftern you want
   - E.g. everyday at midnight `0 0 * * * /path/to/puller/puller`
   - The double "puller" in the path isn't a typo, that needs to point to the binary.
4. By default, logs will be sent to `/var/log/puller`, so make sure the folder exists and the binary has permission to write to that directory.

## Improvements/Next Steps

This is pretty useless at the moment. I'm still trying to decide what I want to do if I have pending local changes. Currently, if there uncommitted changes we just don't attempt to run a `git pull`. 
I have a couple ideas to try, but need to do some testing. You could either `git stash` before `git pull` or `git branch <new-branch>` and then git pull. I feel like the branch method may be less obvious, but, again, I still need to think about it.

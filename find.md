#!/usr/bin/env python3
"""
#find -H -mount -ignore_readdir_race -maxdepth 1 -files0-from d -printf '%y\t%n\t%i\t%h\t%p\t%s\n'
find 
-H 
/etc/profile.d 
-mount 
-ignore_readdir_race 
-mindepth 1 
-maxdepth 1 
-printf '%y\t%n\t%i\t%s\t%P\n'
"""

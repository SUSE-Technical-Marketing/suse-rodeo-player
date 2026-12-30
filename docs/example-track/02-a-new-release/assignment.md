---
title: "Chapter 2: A new release"
teaser: Give your work a name.
difficulty: basic
tabs:
- title: Terminal
  type: terminal
- title: Website
  type: service
  port: 8080
---
# Chapter 2: A new release

Tonight's version needs a name, so that everyone knows which one is live.

# Task 1: Name the release

This release is called [[ Instruqt-Var key="RELEASE" hostname="kvm-host" ]]. Write that in a file:

```bash,run
cd ~/website
echo "[[ Instruqt-Var key="RELEASE" hostname="kvm-host" ]]" > release.txt
cat release.txt
```

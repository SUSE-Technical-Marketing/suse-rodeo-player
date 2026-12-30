---
slug: the-first-day
id: abc123def456
type: challenge
title: "<span id="sample.1" lang="en" hist="bakery">\U0001F950 Chapter 1: The Baker's First Day</span>"
teaser: <span id="sample.2" lang="en" hist="bakery">A teaser with a <span id="sample.3" lang="nolang" no>span</span>
  that goes on
  over three lines.</span>
notes:
- type: text
  contents: |
    <span id="sample.4" lang="en" no>
    # A heading in the notes

    Tab titles are not read from here.
    </span>
tabs:
- id: aaaaaaaaaaaa
  title: Shop UI
  type: service
  hostname: kvm-host
  path: /
  port: 8443
  protocol: https
- id: bbbbbbbbbbbb
  title: Shop Terminal
  type: terminal
  hostname: kvm-host
- id: cccccccccccc
  title: Oven UI
  type: service
  hostname: kvm-host
  port: "30002"
difficulty: basic
timelimit: 2400
enhanced_loading: null
---

<span id="sample.5" lang="en" hist="bakery">🥐 Chapter 1: The Baker's First Day</span>
==========================

<style type="text/css">
  * { font-family: suse; }
  .story { border-left: 5px solid #d4af37; }
  /* a tag in a comment: only code blocks inside <div class="cred"> */
  .cred > div { margin: 0; }
</style>

<img class="logos" alt="Welcome!" src="../assets/welcome.png"/>

<div id="101" class="story">
<span lang="en" id="sample.6" hist="bakery">
The oven of <b class="shop">The Sample Bakery</b> is cold. *"We need <span id="sample.7" lang="nolang" no>bread</span>s by noon,"* says the baker.
</span>
</div>

<span id="sample.8" lang=en no>
This span opens here and ends below another heading.

## <b class="hovereffect">What is <span id="sample.9" lang="nolang" no>dough</span>?</b>

- **<span id="sample.10" lang="nolang" no>Flour</span> + <span id="sample.11" lang="nolang" no>water</span>/<span id="sample.12" lang="nolang" no>salt</span>**: nested tags in a list
- <span class="danger">A span that stays, with <span lang="en">one that goes</span></span>

| Before | <span id="sample.13" lang="nolang" no>After</span> |
|--------|-------|
| cold | <span id="sample.14" lang="nolang" no>warm</span> |

<div class="missionbox">

## 🎯 Objectives

1. Open the shop
2. Light the oven

</div>

<span id="sample.15" lang="en" hist="bakery">
> [!NOTE]
> A callout inside a span.
</span>

🔐 Login Credentials
=============================

Your credentials:
</span>

<span id="sample.16" lang="nolang" no>Password</span>:

<div class="cred">

```txt
[[ Instruqt-Var key="RANCHER_PASSWORD" hostname="kvm-host" ]]
```

</div>

Nobody set this one: [[Instruqt-Var key="NOT_SET" hostname="kvm-host"]].

- in a tag: <a href="https://kvm-host.[[ Instruqt-Var key="_SANDBOX_ID" hostname="kvm-host" ]].instruqt.io:8443">https://kvm-host.[[ Instruqt-Var key="_SANDBOX_ID" hostname="kvm-host" ]].instruqt.io:8443</a>
- with a path: [the oven](https://kvm-host.k7q2mx.instruqt.io:30002/dashboard?a=1)
- on a port without a tab: https://kvm-host.k7q2mx.instruqt.io:9999/x
- not in a tag: [[ Instruqt-Var key="_SANDBOX_ID" hostname="kvm-host" ]]

What happens in an oven?
========================

A plain section, which belongs to the task after it.

📊 Task 1: Open the shop
===================================================

Go to the </span> [button label="Shop UI" variant="success"](tab-0) <span id="sample.17" lang=en> tab, or the [button label="<span id="sample.18" lang="nolang" no>Shop</span> Terminal" variant="success"](tab-1), or the [button label="Oven UI"](tab-2).

![open.gif](../assets/open.gif)

Notice the <img class="embedded_img" desc="three dots" src="../assets/dots.png"/> at the end.

# <span id="sample.19" lang="en">Task 2 - Light the oven</span>

```bash,wrap,run
# a comment, not a heading
if [[ "${OVEN}" ==  "" ]]; then
  echo "cold" > /tmp/oven
fi
```

~~~
Not a heading either
====================
~~~

<div style='align: middle; margin: 15px;'>
  <img class="animatedgif" src="../assets/oven.gif"/>
</div>

💾 Bonus Drill: <span id="sample.20" lang="nolang" no>knead</span> by hand (optional)
====================================================================

1. Set the **Name** to
<div class="cred">

```txt
sample-dough
```

</div>

2. Click **Create**

💼 Why does this matter?
========================

<span id="sample.21" lang="en" hist="bakery">Because bread is good.</span>

📚 More information
===================

- [Documentation](https://example.com/)

<script>
  document.title = "not run";
</script>

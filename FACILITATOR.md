# Facilitator Guide: AI Fluency Lab — Spec-Driven Development & Vibe Coding

This guide is for in-person facilitators running the lab. Students work from [README.md](./README.md).

---

## 1. Before the Lab

**Room / environment setup:**
- Confirm projector or screen share is working. Students benefit from watching a facilitator run prompts live.
- Ensure the repo is accessible: `https://github.com/DataDog/coding-with-agents-lab-one`

**Student prerequisites (verify before starting):**
- Ensure they complete the prerequisite section in the `README.md` file
- Having this up on the screen as students filter in can reduce lab startup friction

**Recommended pre-lab check (5 min before students arrive):**

```bash
cd coding-with-agents-lab-one
make start
```

Confirm the app loads at `http://localhost:8888`. If it doesn't, you may need to include additional startup caveats for the students.

---

## 2. Timing Guide

Full 45-minute schedule:

| Time | Activity | Notes |
|------|----------|-------|
| 0–2 min | Intro / framing | What are spec-driven dev and vibe coding? Why does it matter? |
| 2–14 min | Activity 1: Orient | Build and run app, Claude explores codebase, creates `CLAUDE.local.md` |
| 14–39 min | Activity 2: Spec-Driven | Write spec prompt, Claude plans, implement SL-142, PR |
| 39–52 min | Activity 3: Vibe Coding | Minimal prompt, implement SL-155, PR |
| 52–60 min | Activity 4: Reflect | Decision framework, discussion, `/insights` |

**If time is tight, cut in this order:**
1. Simplify VCS steps — do one PR instead of two, or demo the VCS workflow instead of hands-on (-5 min)
2. Skip the "bad prompt" discussion in Activity 3 (-3 min)
3. Merge Activity 4 into the end of Activity 3 (-3 min)

**Discussion time boxes — enforce these to protect the schedule:**
- Activity 1 debrief: **2 min max**
- Activity 2 "Watch for" discussion: **1 min max**, then keep moving
- Activity 4 debrief questions: **3 min max** — cut to one question if behind

> Activity 4 covers 8 tasks in 10 min. Protect it by cutting Activity 3 discussion first if you're running late.

---

## 3. Common Stumbling Points

**"I can't get access to Claude Code CLI" / first-time setup issues**
- Point students to the internal setup guide: [Getting Started with Claude Code](https://datadoghq.atlassian.net/wiki/spaces/AIDEVX/pages/5161190828/Getting+Started+with+Claude+Code)
- Covers access provisioning, authentication, and first-run setup end to end.
- If the student has the VS Code/Cursor Claude Code extension but not the CLI: they are different tools. This lab requires the CLI (`claude` in the terminal).

**"I'm getting an error that's unexpected or unique to my environment"**
- First question to ask: "Have you just shown it to Claude?"
- If Claude's first suggestion doesn't fix it, have the student share the new error and ask Claude to try a different approach. Iterating with Claude on a live error is itself a skill worth reinforcing.

**"make start doesn't work" / backend won't start**
- Most common cause: student is running from the wrong directory. `make start` must be run from the repo root.
- Second cause: Go not installed or wrong version. Run `go version` to check.
- Third cause: port 8888 already in use. Run `lsof -i :8888` to find the process and kill it.

**"Claude is asking me unexpected questions"**
- This is intentional! Pause and read what Claude is asking.
- If the question seems unrelated to what the student asked, they likely need to add more detail to their prompt.
- The `.claude/settings.json` file pre-approves common commands. If Claude is asking for permission on something routine, it may not be covered — the student can approve once or add it to settings.

**"The plan step feels like it's stuck / taking forever"**
- Activity 2's planning step takes 2–5 minutes. This is normal.
- Use this time: ask students "what would you check in a code review? Which ACs are easiest to miss?"
- If it's been more than 8 minutes, Claude may be confused by the prompt. Have the student `/clear` and try again with `/model claude-sonnet-4-6` verified.
- Worst case scenario, have them follow along with a coworker nearby.

**"gh merge is blocked"**
- Expected behavior. The `deny` rule in `.claude/settings.json` blocks `gh merge` at the Claude level.
- Do NOT remove the deny rule; it's there to prevent accidental PR merges.

**"I can't see my PR / branch was rejected"**
- Branch protection may be blocking the push. Confirm the student is using a `feat/<username>/` prefixed branch name.
- Have them run `gh api user --jq '.login'` to confirm their username and double-check the branch name.

**Claude giving unexpected or repetitive output**
- Cause: Context window polluted from an earlier failed command.
- Fix: Have the student run `/clear` to reset context, then re-issue the last prompt.
- If unresolved: run `/model` to confirm the correct model is set, then `/clear` again.
- Note: `/clear` resets Claude's memory of the conversation — it does not undo file changes.

---

## 4. Facilitation Tips

**Managing students who race ahead:**
- **Optional challenges** (in README order):
  - Activity 2: Add a "sort by" control using vibe coding — no spec
  - Activity 3: Add a "Popular" badge for books with average rating above 4.5
- Fast finishers can also explore `.claude/settings.json` and try adding/removing allow rules.
- Or have them run `/insights` to reflect on their session.

**Prompting discussion during "Watch for" moments:**
- Activity 1: "What surprised you about the order Claude read the files?"
- Activity 2 (after planning step): "Before you approve — did the plan cover the `minRating` edge case? What about URL state?"
- Activity 2 (after implementation): "Did Claude handle books with zero reviews correctly? How would you test that?"
- Activity 3: "You gave Claude much less information. Where did it do well? Where did it guess?"

**Suggested debrief questions (Activity 4):**
- "When would you choose spec-driven development for your own work?"
- "What's the smallest change you'd still write a spec for?"
- "How do you decide when AI output is 'good enough' vs. needs revision?"
- "What would have happened if you used Activity 3's casual prompt on SL-142?"

**General facilitation notes:**
- The contrast between Activities 2 and 3 is the core lesson. Keep coming back to it.
- Students often underestimate the value of the planning step. When Claude reads 5 files and cross-references them against the spec, it's doing the same analysis a senior engineer does — encourage students to review the plan critically, not just approve it.
- The "95% confident" phrase in the Activity 2 prompt is deliberate. Discuss why asking Claude to express confidence before starting leads to better output.
- **You don't need to know everything.** If a question goes beyond the lab scope, say: "I'm not sure — let's ask Claude together," or point to Dive Deeper and move on. Modeling the tool is more valuable than having the answer.

---

## 5. Filling Time & Referring Outward

**Redirect off-script questions with one line:**
> "Great question — that's in the **Dive Deeper** section at the bottom of the README. Explore it after the lab, or right now if you're ahead."

**When to invoke Dive Deeper:**

| Student asks about… | Point them to… |
|---------------------|----------------|
| Real-world AI workflows | Brad's posts + Opinionated Workflows |
| Slack communities to join | `#ai-devx`, `#claude` |
| Hooks, permissions, or statusline | "If you have extra time" items 1–3 in Dive Deeper |
| Finishing early | Optional challenges listed in Dive Deeper |

**Time-fill menu (ranked by setup effort):**
1. **No setup:** `/insights` — ask Claude to summarize what it learned this session
2. **No setup:** Explore `.claude/settings.json` — modify an `allow` or `deny` rule and observe the behavior change
3. **No setup:** Run `/statusline` to configure the persistent status bar
4. **Minimal setup:** Try [Claude Code hooks](https://code.claude.com/docs/en/hooks) — add a lint check that fires on every file edit
5. **Discussion:** Ask the group: "Where in your real work would plan mode change your approach?"

---

## 6. Branch & PR Setup

**Branch protection settings (recommended for the shared repo):**
- Protect `main`: require PR reviews, no direct pushes
- Allow branch creation matching `feat/**` for all authenticated org members

**Username-scoped branch pattern:**
Students use `feat/<username>/<feature>` branch names, e.g.:
- `feat/jsmith/search-filter-pagination`
- `feat/jsmith/new-badge`

This prevents conflicts when multiple students push to the same repo simultaneously. Have students run `gh api user --jq '.login'` to confirm their username before the Ship It steps.

---

## 7. Feedback Collection

After the lab, direct students to the survey:

> TODO: [Take the survey](https://forms.gle/PLACEHOLDER) — your feedback directly shapes future labs.

As a facilitator, note any recurring stumbling points and share them in `#ai-devx` or open an issue on the lab repo. The most valuable feedback is specific: "3 students got stuck at X because Y."

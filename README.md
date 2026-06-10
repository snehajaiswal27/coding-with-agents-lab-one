# AI Fluency Lab: Spec-Driven Development & Vibe Coding

The intention of this lab is to empower you with high-level AI development concepts that you can use to customize your unique tooling. 

In this lab you will use Claude Code CLI to:
1. Analyze the existing codebase
2. Perform two types of AI-assisted development methods (spec driven design and vibe coding) by building features on this codebase
3. Create commits and PRs
4. Self-improve on future tasks

This lab has been designed to provide value to a wide audience. Future labs will cater to specific audiences and roles.

P.S. Your feedback is used to improve these labs! [Take the survey](https://docs.google.com/forms/d/e/1FAIpQLSc3QGaHiUc4zJ6DmB4O6zOLuCcBioXjuOyTmBuMP0atdlCo9A/viewform)

**Expected Time to Complete Lab:** ~45 minutes

--

## Prerequisites

Before starting, verify your environment:

- [ ] **Go 1.26+** installed: `go version` (if missing or outdated, run `make setup`)
  - **Note**: Restart your terminal after running `make setup` for version changes to take effect.
- [ ] **Node.js 25+** installed: `node --version` (if missing or outdated, run `make setup`)
  - **Note**: Restart your terminal after running `make setup` for version changes to take effect.
- [ ] **Claude Code CLI** installed and authenticated: `claude --version` - Reference: ([Installing Claude Code @ Datadog](https://datadoghq.atlassian.net/wiki/spaces/AIDEVX/pages/5161190828/Getting+Started+with+Claude+Code))
- [ ] **Claude model** set to Sonnet 4.6: run `/model` in Claude Code CLI and confirm the following option is selected:
  - `1. Default (recommended) ✔  Use the default model (currently Sonnet 4.6) · $3/$15 per Mtok`
    - **Note**: If you don't see Sonnet 4.6, upgrade Claude to the latest version and try again.
- [ ] **gh CLI** installed and authenticated: `gh --version && gh auth status`
- [ ] **IDE with an integrated terminal** (VS Code, Cursor, or JetBrains): open the project with your IDE so you can watch files update as Claude works

> **Claude Code CLI vs. Claude IDE extension:** This lab uses the **Claude Code CLI** — the `claude` command you run in a terminal. If you have the VS Code or Cursor Claude Code extension installed, you can leave it, but **don't use it for this lab**. The CLI is what we use here because it has a more robust feature set including full shell access and supporting the `.claude/settings.json` allow/deny permission capabilities.

### Clone the Repository

```bash
git clone https://github.com/DataDog/coding-with-agents-lab-one.git
cd coding-with-agents-lab-one
```

--

## Activity 1: Orient

In this activity, you will build and run the ShelfLife app, explore the codebase using Claude Code in plan mode, and create a `CLAUDE.local.md` context file that will improve AI output for the rest of the lab.

> **Set up your workspace first:** Open this project in your IDE, then use the IDE's integrated terminal for all commands in this lab. Watching files appear and update in real-time as Claude writes code is a significant part of this lab's experience.

### Step 1: Start the app

Start the demo app by running the following command from the root of this repository:

```bash
make start
```

> **Note:** This checks Go and Node versions, builds the frontend, and starts the backend in one step. If your Go or Node version is outdated, run `make setup` first (installs/upgrades via Homebrew). Restart your terminal after running `make setup` for version changes to take effect.

Open http://localhost:8888 in your browser. You should see the ShelfLife book catalog.

### Step 2: Tour the app

Briefly explore the app to get an overall idea of what currently exists.

1. **Catalog page** (`/`): Browse 20 books with covers, titles, authors, and genres
2. **Book detail** (`/book.html?id=1`): Click any card to see details and reviews
3. **Reviews**: Users can select stars and write a review on any book
4. **Stats page** (`/stats.html`): See total books, average rating, and genre breakdown

### Step 3: Stop the app

Return to your terminal and press `CTRL+c` to stop the demo app for now.

### Step 4: Explore the Codebase with Claude

Instead of skimming files manually, let Claude Code explore and analyze the codebase for you. 

From the root of this repository, start Claude Code CLI in your terminal.

```bash
claude
```

> **Trust this repository:** On first launch, Claude Code may prompt you to confirm whether you trust the project in this directory. Click **Yes, proceed** to allow it to read your project files and settings.

> **NOTE**: Ensure your Claude model is set to `Sonnet 4.6` - you can check by running `/model` in your Claude Code CLI.

Within the Claude Code CLI, press `SHIFT+TAB` until you see **plan mode on** in the bottom left.

> **NOTE**: Plan mode analyzes tasks without making changes
> 
> | Mode | Description |
> |---|-------|
> | **Plan Mode** | Ideal for complex tasks, Claude analyzes the codebase and outlines changes without executing them. |
> | **Auto-Accept Mode** | Claude Code applies edits and commands immediately without requiring approval, useful for repetitive tasks. |
> | **Normal Mode** | Requires confirmation for file modifications. |


Now paste the prompt below into Claude Code to have it explore and analyze the codebase:

```markdown
Explore this codebase and explain it to me. I want to understand:

1. The overall architecture - what's the backend, frontend, and how do they connect?
2. Key files and what each one does
3. How data flows through the app (e.g., what happens when a user adds a book?)
4. Any conventions or patterns I should know about (naming, file organization, etc.)
5. What CLAUDE.md tells you about working in this repo

Take your time reading the files. I'd rather have a thorough explanation than a quick guess.

After you explain it to me, save your findings as a CLAUDE.local.md file in the project
root. Structure it as concise reference notes (not a tutorial) - the kind of cheat sheet
a developer would want on day 2 after the initial walkthrough fades. Include: architecture
summary, file map with one-line descriptions, data flow notes, and any conventions worth
remembering.
```

**What to watch for:**

- Press `CTRL+o` to watch Claude's processing (**Note**: toggle back if it seems to stall — Claude may be waiting for your input)
- Watch how it synthesizes information across multiple files

After Claude finishes, approve (or modify) the plan. Once completed, open `CLAUDE.local.md` and review the output - is there anything you'd add or modify?

> **`CLAUDE.md` vs `CLAUDE.local.md`:** `CLAUDE.md` is **team context** — checked into git, shared with all contributors. `CLAUDE.local.md` is **personal context** — gitignored, per-developer. Claude reads both automatically. 

Context quality is **the #1 input you control for higher quality AI output**. You just created a context artifact (`CLAUDE.local.md`) that will improve Claude's output in Activities 2 and 3. For Claude these context artifacts are called [Memory Management](http://code.claude.com/docs/en/memory).

<details>
<summary><strong>Optional Challenge: Activity 1</strong></summary>

Ask Claude to generate an ASCII architecture diagram of the full data flow — from HTTP request to JSON response to DOM update — and append it to your `CLAUDE.local.md`.

</details>

In the following sections, you'll implement two features using two different AI-assisted development methods.

| Ticket | Feature | Complexity | Workflow |
|----|-----|------|-----|
| **[SL-142](./jira-issues/SL-142.md)** | Search, filtering & pagination | Medium (5 files, 10 ACs) | Spec-driven development |
| **[SL-155](./jira-issues/SL-155.md)** | "New" badge on recent books | Small (2 files, 4 ACs) | Vibe coding |

Feel free to proceed.

--

## Activity 2: Spec-Driven Development - SL-142

In this activity, you will translate a JIRA issue into a detailed implementation spec, feed it to Claude Code CLI, and implement search, filtering, and pagination across 5 files. This is the spec-driven workflow - you invest upfront in a precise prompt to handle a complex, multi-file feature.

The ticket file is the *input*. The spec prompt is the *craft*.

### Step 1: Review the JIRA issue

Review JIRA issue [SL-142](./jira-issues/SL-142.md). The prompt below is an example of spec-driven development, which helps transform larger, more complex tickets into precise AI instructions.

### Step 2: Implement the new feature with Claude

Return to your Claude Code CLI and press `SHIFT+TAB` to ensure you see **plan mode on** in the bottom left of your Claude Code CLI.

Now paste this prompt into Claude Code:

```markdown
I need to implement the feature in jira-issues/SL-142.md - search,
filtering, and pagination for the ShelfLife book catalog. Before writing any
code, please read the existing codebase to understand the architecture, then
propose a plan.

Here is my implementation spec based on the ticket:

## Requirements (SL-142)

**API changes to GET /api/books:**
- Accept query params: q (search title+author, case-insensitive partial match),
  genre (exact match), minRating (1-5, filter by avg review rating),
  page (default 1), limit (default 12)
- Response: { books: [...], totalCount, page, totalPages }
- Each book includes computed averageRating from reviews
- Books with no reviews: include when minRating omitted, exclude when specified

**New endpoint GET /api/genres:**
- Returns distinct genres from the in-memory book data

**Frontend (frontend/public/index.html, frontend/src/app.ts, frontend/public/style.css):**
- Search bar + genre dropdown (from /api/genres) + min rating selector
- Results update without full page reload
- Pagination controls below book grid (Prev/Next + page indicator)
- URL query string reflects state (?q=tolkien&genre=Fantasy&page=2)
- Auto-execute search on page load if URL has query params
- "No books found" message for empty results

**Constraints:** Don't break existing add-book, book-detail, or review features.
Remember to rebuild the frontend after TS changes: cd frontend && npm run build

Please:
1. Read the existing files and summarize the current architecture
2. Use the AskUserQuestion tool to ask me questions until you are 95% confident in the approach
3. Propose a step-by-step implementation plan
4. Wait for my approval before writing code
```

The explicit call to have Claude use its native `AskUserQuestion` tool will result in it asking you clarifying questions about your intended implementation instead of making assumptions. 

Read and respond to Claude's questions using your judgment and discretion. Select **Submit answers** when complete.

**What to watch for:**

- Press `CTRL+o` to watch Claude's processing (**Note**: toggle back if it seems to stall — Claude may be waiting for your input)
- Claude will propose a multi-step plan

> **While Claude plans:** Claude is reading several source files, cross-referencing them against your spec, identifying where each change needs to land, and ordering steps to avoid breaking existing behavior — the same analysis a senior engineer does before touching an unfamiliar codebase, except you prompted it. As you wait: think about what you'd check in a code review. Which acceptance criteria are easiest to miss? Reviewing the plan carefully before approving is your highest-leverage moment.

### Step 3: Review the plan

Before approving the plan:
1. Ensure the plan is aligned with your intentions and that it covers all the acceptance criteria
2. Ask Claude to save the plan in .claude/plans/YYYY-MM-DD-SL-142.md

> "A bad line of code is **a bad line of code**. But a bad line of a plan could lead to **hundreds of bad lines of code**. And a bad line of research, a misunderstanding of how the codebase works or where certain functionality is located, could land you with **thousands of bad lines of code**."
> - **Dex Horthy**, the person who coined “Context Engineering” as a term.

When you are satisfied with the plan, accept it and allow Claude to execute the plan.

> **Note**: When switching from **Plan** to **Execute**, Claude will ask to clear its context window and start a fresh one with the plan; this is highly recommended to optimize usage of the context window.

Watch the changes Claude makes with your discretion to ensure they are reasonable - you can press `CTRL+c` at any time to interrupt Claude Code's activites and steer Claude to better align with your intentions.

### Step 4: Verify task completion with Claude

When Claude completes its task, ask Claude to verify the implementation against the issue. Verification loops are an important way to ensure code quality and task completion.

Paste the following prompt into Claude:

```markdown
Read jira-issues/SL-142.md and review the current implementation against
every acceptance criterion in the ticket. For each AC, tell me: is it fully
met, partially met, or missing? Be specific — reference the actual code or
behavior, not just whether the feature exists.
```

Were all acceptance criteria met? If any were missed or only partially implemented: how could you change the prompt next time to ensure they are? How can you address the gap right now — a follow-up prompt, a manual fix, or an updated spec?

Remember - you ship it, you own it.

### Step 5: Verify task completion in the demo app

Open a second terminal window, then run the following to start your newly updated demo app:

```bash
make start
```

Open **http://localhost:8888** in your browser and manually verify the new functionality:

- Type a search term into the search box — results should filter as you type
- Use the genre dropdown to filter by a specific genre
- Use the rating filter to narrow results by minimum rating
- Navigate through multiple pages using the pagination controls
- Reload the page with filters applied — confirm the URL reflects the current state and results persist

Feel free to continue dialogue with Claude if you would like to modify any aspect of the implementation.

> **Tip:** You can drag and drop a screenshot directly into the Claude Code terminal — Claude will read it as part of your next message.

Press `CTRL+c` to stop the demo app when you are complete.

### Step 6: Ship it with Claude

In this section, you'll turn your work into a PR - the desired output of this activity. 

Return to your Claude Code CLI and press `SHIFT+TAB` until you see **plan mode on** in the bottom left.

Paste this prompt into Claude Code:

```markdown
Run `gh api user -q '.login'` to get my GitHub username, then create a
branch called feat/<username>/search-filter-pagination (substituting my actual
username), stage all changes, and commit with a conventional commit message
summarizing the work. Then push and open a PR titled "SL-142: Search,
filtering & pagination" with a summary of what changed and a test plan.
```

> **Note**: If `gh` commands fail, create the branch and PR manually.

Review Claude's plan before approving. Would you change anything?

When you are satisfied with the plan, accept it and allow Claude to execute the plan.

Feel free to review the pull request in GitHub when Claude has finished, then continue to the next step.

### Step 7: Prepare for the next activity

Before starting Activity 3, analyze and reset your Claude Code session. Long conversations accumulate context that can slow responses and confuse unrelated tasks. Run these commands inside Claude Code:

- `/cost` - check token usage for this session
- `/context` - see the contents of your current context window (remember that your context window has been cleared several times throughout this activity and this is only the current state)
- `/clear` - clear the context window and start with a fresh one

What percentage of your context window was utilized by performing the previous task (shipping your changes) with Claude?

<details>
<summary><strong>Optional Challenge: Activity 2</strong></summary>

SL-142 has 10 acceptance criteria but no automated tests. Ask Claude to write Go tests in `backend/data_test.go` (or a new `backend/search_test.go`) that verify at least 3 of the ACs — for example: case-insensitive search, genre filtering, and the `minRating` edge case for books with no reviews. Run `cd backend && go test ./...` when done. Notice how naturally Claude translates acceptance criteria into test cases when the spec language is precise.

</details>

--

## Activity 3: Vibe Coding - SL-155

In this activity, you will point Claude at a JIRA issue with minimal guidance and let it implement a small, self-contained feature. This is the
vibe coding workflow — giving the AI a minimal prompt and trusting it to fill in the details, in deliberate contrast with the detailed spec you
wrote in Activity 2. 

### Step 1: Reset your environment

Activity 2 shipped on its own branch. Return to `main` before starting here so you have a clean baseline:

```bash
git switch main
```

In your Claude Code CLI, run the following command to reset your context window:

```bash
/clear
```

It is best practice to use `/clear` after finishing a task to prevent context pollution.

### Step 2: Review the JIRA issue

Review JIRA issue [SL-155](./jira-issues/SL-155.md). It's in the same format as SL-142, but this time you won't write a spec - you'll just point Claude at the ticket with light guidance.

### Step 3: Implement the new feature with Claude

Return to your Claude Code CLI and press `SHIFT+TAB` to ensure you see **plan mode on** in the bottom left of your Claude Code CLI.

Now paste this prompt into Claude Code:

```markdown
Implement the feature in jira-issues/SL-155.md. The created_at field is
already in the API response. Just needs a CSS badge and a date check in the
card rendering in frontend/src/app.ts. Run cd frontend && npm run build after.
```

### Step 4: Review the plan

Before approving the plan:
1. Ensure the plan is aligned with your intentions and that it covers all the acceptance criteria
2. Ask Claude to save the plan in .claude/plans/YYYY-MM-DD-SL-155.md

When you are satisfied with the plan, accept it and allow Claude to execute the plan.

### Step 5: Verify task completion with Claude

Ask Claude to verify its own implementation against the ticket:

```markdown
Read jira-issues/SL-155.md and check the implementation against each
acceptance criterion. For each AC, tell me: is it fully met or missing?
Reference the actual code — the date check logic and the CSS class.
```

- [ ] Recent books (within 7 days) show a "New" badge
- [ ] Older books don't have the badge
- [ ] Badge is visually distinct (colored pill/tag) and in the upper-right corner of the card
- [ ] No new API endpoints or data model changes were introduced

> **Concept: Iterative Refinement**
> AI-assisted development is a dialogue, not a command. If the badge color isn't right, just say "Make the badge green instead of blue." You don't need to rewrite the prompt.

Remember - you ship it, you own it.

### Step 6: Verify task completion in the demo app

Rebuild and open the app to verify the badge visually:

```bash
make start
```

Open **http://localhost:8888** and check:

- Browse the catalog — most seed books are old and should have **no** badge
- Use the "Add Book" form to add a new book — it should immediately show the "New" badge
- Confirm the badge appears in the **upper-right corner** of the card
- Confirm the badge is a distinct colored pill or tag (not plain text)
- Confirm existing book detail, search, and filter features still work normally

> **Note**: It is expected that you will **not** see the search, filtering, or pagination features from Activity 2 — those changes live on your SL-142 feature branch. Each activity branches independently from `main`.

Feel free to continue dialogue with Claude if you would like to modify any aspect of the implementation.

> **Tip:** You can drag and drop a screenshot directly into the Claude Code terminal — Claude will read it as part of your next message.

Press `CTRL+c` to stop the demo app when you are complete.

### Step 7: Ship it with Claude

Return to your Claude Code CLI and press `SHIFT+TAB` until you see **plan mode on** in the bottom left.

Paste this prompt into Claude Code:

```markdown
Run `gh api user -q '.login'` to get my GitHub username, then create a
branch called feat/<username>/new-badge (substituting my actual username),
stage all changes, and commit with a conventional commit message summarizing
the work. Then push and open a PR titled "SL-155: New badge on recent books"
with a summary of what changed and a test plan.
```

> **Note**: If `gh` commands fail, create the branch and PR manually.

Review Claude's plan before approving. Would you change anything?

When you are satisfied with the plan, accept it and allow Claude to execute the plan.

Feel free to review the pull request in GitHub when Claude has finished, then continue to the next step.

<details>
<summary><strong>Optional Challenge: Activity 3</strong></summary>

Ask Claude to add a second badge — "Popular" — for books with an average rating above 4. No spec. One prompt. See if it gets it right first try.

</details>

### Activity summary

You've now completed two features using two different AI-assisted workflows:

| | Activity 2 (SL-142) | Activity 3 (SL-155) |
|--|--|--|
| **Workflow** | Spec-driven | Vibe coding |
| **Prompt investment** | Detailed spec with edge cases | One-liner referencing the ticket |
| **Scope** | 5 files, API + frontend | 2 files, frontend only |
| **Key takeaway** | Precision pays off for complex work | Speed wins for simple changes |

Neither approach is "better" - the skill is knowing which one to reach for. 

--

## Activity 4: Reflect

In this activity, you will learn tips and tricks that will help level up your Claude Code experience.

### Continuous improvement on your Clauding

In Claude Code, run `/insights` to generate a personalized report on your usage patterns - what's working well, where you can improve, and tips for writing better prompts:

```bash
/insights
```

Skim the suggestions and pick one habit to try in your next session.

### Improve future Claude sessions by updating your context

The `CLAUDE.local.md` you created in Activity 1 captured a snapshot of the codebase — but you've learned things since then. Close the loop by asking Claude to update it. Paste this into Claude Code:

```markdown
Review our conversation and update CLAUDE.local.md with what you learned in
this session. Add a "Session Notes" section with:
- Any gotchas or edge cases discovered while implementing the features
- Prompt patterns that worked well (or didn't)
- Notes on the codebase that weren't obvious from the initial exploration
Keep it concise — this is a reference file, not a journal.
```

Open `CLAUDE.local.md` and review the additions. Would you keep them as-is or edit anything? Would you add any of these to the `CLAUDE.md` file to benefit whoever uses this repository?

### Apply these concepts to your work

Think of a task in your current work that is tedious, repetitive, or just takes longer than it should. Maybe it's reading a large PR before reviewing it, writing a release summary, understanding an unfamiliar codebase, or generating test cases.

- **Is it closer to SL-142 or SL-155?** (multi-file + edge cases vs. simple + contained)
- **Which workflow fits?** (spec-driven or vibe coding)
- **What would your opening prompt look like?** Spend 2 minutes drafting it here or in a scratch file — not to run it, just to practice the translation from "thing I want" to "precise AI instruction."

### Concept Recap

1. **Context is the Bottleneck** - `CLAUDE.md` and detailed prompts give AI the context it needs
2. **Task Decomposition** - Match task complexity to the right workflow
3. **Specification as a Thinking Tool** - Writing specs forces you to think first
4. **Verification Over Trust** - Always review AI output critically
5. **Iterative Refinement** - AI dev is a conversation, not a one-shot command
6. **Skill Remains Essential** - You must understand tech concepts to steer and evaluate AI output
7. **Context as a Living Document** - `CLAUDE.local.md` grows with your sessions; updating it is part of the workflow, not just setup

## Dive deeper

### Internal Datadog resources

- Slack: `#ai-devx`, `#claude`
- [Install Claude Code](https://datadoghq.atlassian.net/wiki/spaces/AIDEVX/pages/5161190828/Getting+Started+with+Claude+Code)
- [AI Development @ Datadog - ALQ](https://datadoghq.atlassian.net/wiki/spaces/ENG/blog/2026/01/21/6105792786/The+year+coding+sped+up+100x)
- [Coding Agents for Beginners - Brad Carter](https://datadoghq.atlassian.net/wiki/spaces/ENG/pages/6106120736/Using+Coding+Agents+For+Beginners)
- [Steering Coding Agents - Brad Carter](https://datadoghq.atlassian.net/wiki/spaces/ENG/pages/6105825835/Steering+Coding+Agents)
- [Claude Code tips - Loris Fridel](https://datadoghq.atlassian.net/wiki/spaces/SECENG/pages/6101598570/Claude+Code+Tips)
- [Everyday Claude Code workflow - Mat Brown](https://datadoghq.atlassian.net/wiki/spaces/~820063516/pages/5870288908/Everyday+Claude+Code+Workflow)
- [AI Success stories @ Datadog](https://datadoghq.atlassian.net/wiki/spaces/ENG/pages/6082658360/AI+Success+Stories+Tips)
- [Opinionated AI Dev workflows](https://datadoghq.atlassian.net/wiki/spaces/ENG/pages/6104252954/Opinionated+AI+Workflows)
- [Bits of AI - Diamonds R&D blog](https://datadoghq.atlassian.net/wiki/spaces/dAItadog/blog/2026/02/08/6206096173/Bits+of+AI+Issue+72+-+RenAIssance+2.0)
- [Security Standards for Auto-Run Commands with Coding Agents](https://datadoghq.atlassian.net/wiki/spaces/SECENG/pages/5508694827/Security+Standards+for+Auto-Run+Commands+with+Coding+Agents+ie.+Cursor+Claude+Code+on+a+Developer+s+Laptop)

### If you have extra time

1. **Explore Claude Code permissions** — Claude Code has three permission modes (plan, normal, auto-accept) that you've already used, but you can also fine-tune which commands are pre-approved or blocked. Open `.claude/settings.json` in this repo to see how the lab is configured:
   - **allow**: build/run commands (`npm run build`, `go run .`), read-only tools (`tree`, `ls`, `git status`, `git diff`, etc.), and `gh pr` read commands are pre-approved so Claude doesn't prompt you each time
   - **deny**: `gh merge` is blocked — Claude will always ask before attempting to merge the PR, preventing accidental PR merges

   Try adding or removing an allow rule and see how Claude's behavior changes. Read more: [Claude Code permissions](https://code.claude.com/docs/en/permissions)

2. Try [Claude Code hooks](https://code.claude.com/docs/en/hooks) - automate linting, formatting, or custom checks that run on every file edit

3. Run `/statusline` in Claude Code to configure a persistent status bar showing model, cost, and context usage - handy for keeping tabs on your session at a glance

> Facilitating this lab in person? See [FACILITATOR.md](./FACILITATOR.md).

### Please provide feedback!

[Feel free to take the survey](https://docs.google.com/forms/d/e/1FAIpQLSc3QGaHiUc4zJ6DmB4O6zOLuCcBioXjuOyTmBuMP0atdlCo9A/viewform) - your feedback directly shapes future labs.
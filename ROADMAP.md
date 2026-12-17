# Awoofle Roadmap

A short plan for getting Awoofle from a landing page to a working app on the free Vercel plan. Each phase builds on the one before it.

> Built with Opus 5.5 Medium with the prompts:

> Can you build a small roadplan using @README.md
> Leave the undecided things, like the tech stack, marked.

Items marked ❓ **Undecided** still need a decision.

## Phase 0: Landing page (done)
- [x] Logo and exported sizes
- [x] `index.html` with sticky header, Sign up / Log in buttons and a second section

## Phase 1: Project setup
- [ ] ❓ **Undecided:** framework. Needs to deploy to Vercel easily (e.g. Next.js). Move the landing page into it
- [ ] Deploy to Vercel from the GitHub repo
- [ ] ❓ **Undecided:** database, **Neon** or **Supabase** (both free Postgres). Connect it through Vercel's storage marketplace
- [ ] Connect **Vercel Blob** for photos and videos
- [ ] Write the database tables: `users`, `posts`, `post_edits`, `comments`, `likes`

## Phase 2: Accounts
- [ ] ❓ **Undecided:** sign-up provider, **Auth.js**, **Clerk** or **Supabase Auth**
- [ ] Sign up and log in with email/username
- [ ] Only logged-in users can post, edit, comment or like

## Phase 3: Posts
- [ ] "New post" form: breed, tendencies, rough location, photo/video, notes
- [ ] ❓ **Undecided:** exact post title format (breed + location "or something like that")
- [ ] Upload photos/videos from the browser straight to Vercel Blob (the free plan can't take big files through the server)
- [ ] Post page that shows all of a post's information
- [ ] Feed page that lists posts

## Phase 4: Map
- [ ] Map with **Leaflet** + **OpenStreetMap** (free, no API key)
- [ ] Pin for each post; clicking a pin opens the post
- [ ] Pick the rough location by clicking on the map in the "New post" form

## Phase 5: Comments and likes
- [ ] Comments under each post (they act as its description)
- [ ] Like / unlike posts and comments, one like per user

## Phase 6: Ranking and user moderation
- [ ] ❓ **Undecided:** how edits work, e.g. users suggest edits and vote on them instead of changing the post directly
- [ ] ❓ **Undecided:** scoring algorithm, e.g. likes weighted by age, or the Wilson score
- [ ] Rank posts and edits by that score, so each post shows its best-rated edits and the feed shows the most-liked posts first
- [ ] Sort the feed and the map's list by that score

## Phase 7: Polish and presentation
- [ ] Works on phones
- [ ] Fill the app with sample posts for the demo
- [ ] Explain the data structures and the ranking algorithm in the presentation

<p align="center">
  <img src="logo/master-files/logo-optimized.svg" width="160">
</p>
<h1 align="center">Awoofle</h1>
<p align="center">For shelterless dogs.</p>

# Group Project for Introduction to Algorithms & Data Structures
### Project Idea:
- Website where people publish **statistics**, **location**, **etc**. about **shelterless** dogs. Offering people to take them into their **care**. New problem, might include brawling with the government. I like this one.

# Awoofle: Expanded
Simple **user-driven** website with a couple or few pages.
People can create *posts* or edit existing ones with additional stuff.
Users can submit information such as:
- Dog breed (as much as the user can tell)
- Tendencies
- Rough location
- Photo/Video (uploaded straight from the device)
- Notes
- Comments

Every user must first sign-up to an account using an email/username.
The security doesn't really have to be anything **otherworldy**. This is a *hobby-ish* project, either way.

Every post's title will be the dog breed + location or something like that.


### Moderation:
Having most edits/posts go through **human moderation** requires a sizeable team of mostly Discord moderators, maybe Redditors too. There are probably algorithms that **score** edits by *popularity* or something and update each post with the most *popular* stuff.

Using this approach means also offloading the "*moderation*" to the users.
The most ***liked*** posts will be the most ***visible*** ones.

### Map:
Having said that users can upload a **rough location** for shelterless dogs, how will we have a visibile, usable, clickable map on the website?

**Vercel** doesn't restrict this at all. A map runs in the visitor's browser, so Vercel isn't involved.
- **Leaflet** with **OpenStreetMap** is free and needs no API key.
- The **Google Maps** JavaScript API needs a key and a billing account.

### Comments:
I think the comments will serve as the **biggest** *description* of each post, so there is no need for a separate *description* section.

### Database and Storing Information:
Vercel's storage marketplace connects free databases in a few clicks:
- **Neon** or **Supabase** (Postgres) for users, posts, comments and likes.
- **Vercel Blob** for photos and videos.

Sign-up can use **Auth.js**, **Clerk** or **Supabase Auth**, which all have free tiers. So Awoofle can be a working app with real users, not just a presentation.

# Restrictions Imposed By The Required Free Vercel Plan
A free Vercel account works great for some apps and badly for others:
- The server can't keep running in the background or do work on its own.
- No live connections. Chat apps, multiplayer games and anything that pushes updates instantly won't work without paying another service.
- It doesn't keep files. Anything the app saves gets deleted.
- You can't set up the server machine yourself, unlike a VPS.
- Each request has to finish quickly. Long tasks like processing a video will be cut off.
- You can't upload big files through it.
- No commercial use. The free plan is for personal, non-commercial projects. A school project is fine.

None of these restrictions stop the app from working with real users.
Posts, likes and comments only happen when someone makes a request, so nothing has to run in the background or update live.
Data lives in an outside database and file store (see **Database and Storing Information**), not on Vercel's server.

# Other Ideas
- See [ideas.txt](ideas.txt) for some other rough outlines for the project that were not used.

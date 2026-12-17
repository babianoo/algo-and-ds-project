<p align="center">
  <img src="logo/master-files/logo-optimized.svg" width="160">
</p>
<h3 style="text-align: center; color: #d891c9;">
  Awoofle
</h3>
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

Some websites have integration with **Google Maps** or some other service right on the website. Though, I don't know how much **Vercel** will allow this. As a last resort, we'll just add a **visual example image** instead of an actual map. It is just a **prototype**.

### Comments:
I think the comments will serve as the **biggest** *description* of each post, so there is no need for a separate *description* section.

### Database and Storing Information:
Database ***needed***, **Vercel** = <span style="font-size:1.25em; font-weight:bold; color: red">BIG PROBLEM</span>
'Tis a **prototype**, feller.

# Restrictions Imposed By The Required Free Vercel Plan
A free Vercel account works great for some apps and badly for others:
- The server can't keep running in the background or do work on its own.
- No live connections. Chat apps, multiplayer games and anything that pushes updates instantly won't work without paying another service.
- It doesn't keep files. Anything the app saves gets deleted.
- You can't set up the server machine yourself, unlike a VPS.
- Each request has to finish quickly. Long tasks like processing a video will be cut off.
- You can't upload big files through it.

Because of these restrictions, the app can't really function, at least, with users.
**Therefore**, it will take on a role of *presentation* instead. If that makes sense.

# Other Ideas
- See [ideas.txt](ideas.txt) for some other rough outlines for the project.

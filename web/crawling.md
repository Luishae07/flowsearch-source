# Help crawl for flowsearch.org

Run a small program on your computer. It reads websites for flowsearch.org and sends the text back. Nothing else.

## In 3 steps

1. **Get a token.** Press the **Get a token** button above. It looks like `fsc_...`. (You need no account, and nobody has to approve it.)
2. **Download the program.** Get the source from [github.com/Luishae07/flowsearch-source](https://github.com/Luishae07/flowsearch-source) and open a terminal in that folder. You need [Go](https://go.dev/dl/) (version 1.22 or newer).
3. **Run it.**

```
python3 start.py
```

Choose **2**, enter `https://ingest.flowsearch.org` and your token. That's all. It runs by itself and asks for the next job when it's done.

To stop it: `python3 start.py stop`. To look at it: `python3 start.py status`.

## Good to know

- You may wait in line at first. The log says `waiting in line: number N`. That's normal.
- Your first batches are checked by the server and held back for a few minutes. After that they are stored at once.
- The websites you crawl see your computer's IP address.
- It obeys robots.txt and only reads the sites the server gives it.
- It sends plain text only: no HTML, no scripts, no personal data.

## Without start.py

```
go build -o sgcrawl ./cmd/sgcrawl
go build -o fscontrib ./cmd/fscontrib
echo "fsc_your_token" > fscontrib.token
./fscontrib -server https://ingest.flowsearch.org -token-file fscontrib.token
```

## More

- The rules: [ingest.flowsearch.org/api/contribute/policy](https://ingest.flowsearch.org/api/contribute/policy)
- How it is going: [ingest.flowsearch.org/api/contribute/stats](https://ingest.flowsearch.org/api/contribute/stats)
- Add a website of yours instead: [how to add your site](/opencrawling)
- Run a server of your own: [CRAWLING.md on GitHub](https://github.com/Luishae07/flowsearch-source/blob/main/CRAWLING.md)

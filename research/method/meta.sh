#!/bin/bash
# usage: meta.sh repolist > out.tsv   (owner/name per line)
n=0; q=""
emit(){ gh api graphql -f query="query{ $q }" --jq '.data[] | select(.!=null) | [.nameWithOwner,.stargazerCount,.pushedAt,.isFork,.isArchived,.description] | @tsv'; }
while read r; do
  o=${r%%/*}; nm=${r#*/}; n=$((n+1))
  q="$q r$n: repository(owner:\"$o\",name:\"$nm\"){nameWithOwner stargazerCount pushedAt isFork isArchived description}"
  if [ $((n%60)) -eq 0 ]; then emit; q=""; fi
done < "$1"
[ -n "$q" ] && emit

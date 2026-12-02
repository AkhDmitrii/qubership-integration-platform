from common import *
import hashlib
pr=gh('pulls/'+str(int(os.environ['PULL'])))
assert pr['base']['ref']==os.environ['GITHUB_REF_NAME'] and pr['title'].startswith('test(agent): exercise revision recovery')
number=int(pr['head']['ref'].split('/')[2])
assert pr['head']['ref']==f'agent/fix/{number}/46672205971-1'
issue=gh(f'issues/{number}')
assert issue['title']=='Exercise revision cache recovery on the fork'
old=next(c for c in gh('issues/38/comments') if c['user']['login']=='github-actions[bot]' and 'qip-agent-state:v1' in c['body'])
s=json.loads(json.dumps(decode(old['body'],'qip-agent-state')).replace('qip-38/',f'qip-{number}/').replace('"qip-38"',f'"qip-{number}"'))
s['issueNumber']=number
p=s['hostedPublication'];p.update(number=pr['number'],sha=pr['head']['sha'],branch=pr['head']['ref'],url=pr['html_url'],baseRef=pr['base']['ref'],baseSha=pr['base']['sha'])
s['contract']['requirementsSha256']=hashlib.sha256((issue['title']+'\n\n'+issue['body']).encode()).hexdigest()
raw=base64.b64encode(json.dumps(s).encode()).decode()
gh(f'issues/{number}/comments',{'body':'Synthetic prior publication for the fork experiment.\n\n<!-- qip-agent-state:v1 '+raw+' -->'})

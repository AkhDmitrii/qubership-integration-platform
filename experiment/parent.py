from common import *
parent=int(os.environ['PARENT']); run=gh(f'actions/runs/{parent}'); assert run['event']=='issue_comment' and run['status']=='in_progress' and run['head_branch']==os.environ['GITHUB_REF_NAME'] and run['head_sha']==os.environ['GITHUB_SHA'] and run['path']=='.github/workflows/agent-control.yaml'
_,pr,command=run['display_title'].split('|'); assert int(pr)>0 and int(command)>0
receipts=[decode(c['body'],'qip-agent-revision') for c in gh(f'issues/{pr}/comments?per_page=100') if c['user']['login']=='github-actions[bot]' and 'qip-agent-revision:v1' in c['body']]
a=next(a for a in receipts if a['run']=={'runId':parent,'runAttempt':1} and a['commentId']==int(command) and a['pullNumber']==int(pr) and a['workflowSha']==run['head_sha'])
assert a['instruction'] in ['stable','moved','closed','warm-failure']
with open(os.environ['GITHUB_ENV'],'a') as f: print('SCENARIO='+a['instruction'],file=f)

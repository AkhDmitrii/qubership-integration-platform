import os,json,re,base64,subprocess
repo=os.environ['GITHUB_REPOSITORY']
assert repo=='AkhDmitrii/qubership-integration-platform'
def gh(path,body=None):
    cmd=['gh','api','repos/'+repo+'/'+path]
    if body is not None: cmd+=['--input','-']
    return json.loads(subprocess.check_output(cmd,input=json.dumps(body).encode() if body is not None else None))
def decode(body,kind):
    return json.loads(base64.b64decode(re.search('<!-- '+kind+r':v1 (\S+) -->',body)[1]))

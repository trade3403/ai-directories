import React, {useEffect, useRef, useState} from 'react';
import { createRoot } from 'react-dom/client';
import { Alert, Button, Card, Col, ConfigProvider, Empty, Form, Input, Layout, Row, Select, Space, Statistic, Table, Typography } from 'antd';
import 'antd/dist/reset.css';
import './style.css';
import { fetchReport } from './report.js';

const metrics = [
  ['total', '候选外链', '#243b53'],
  ['observed', '检测到', '#16836a'],
  ['missing', '未检测到', '#b85c22'],
  ['unavailable', '不可访问', '#b94450'],
  ['unchecked', '尚未检测', '#64748b'],
  ['other', '其他状态', '#6273a7'],
];
const trendKeys = metrics.filter(([key]) => !['total','unchecked'].includes(key));
const columns = [
  {title:'日期 (UTC)', dataIndex:'day', key:'day'},
  {title:'观测次数', dataIndex:'total', key:'total', align:'right'},
  ...trendKeys.map(([key,title]) => ({title, dataIndex:key, key, align:'right'})),
];

function Trend({rows}) {
  const max = Math.max(1, ...rows.map(row => row.total));
  return <Card title="每日检测趋势" extra={<span className="muted">观测次数 · UTC</span>}>
    <div className="legend">{trendKeys.map(([key,title,color]) => <span key={key}><i style={{background:color}}/>{title}</span>)}</div>
    {rows.every(row => row.total === 0) ? <Empty description="此时间段暂无检测记录" /> :
      <div className="chart" role="img" aria-label="每日检测次数堆叠柱状图，详细数字见下方表格">
        {rows.map(row => <div className="chart-slot" key={row.day} title={row.day + '：' + row.total + ' 次'}>
          <div className="bar" style={{height: (row.total/max*100)+'%'}}>
            {trendKeys.map(([key,,color]) => row.total > 0 ? <div key={key} style={{flex:row[key],background:color}}/> : null)}
          </div>
        </div>)}
      </div>}
    <div className="axes"><span>{rows[0]?.day}</span><span>{rows.at(-1)?.day}</span></div>
  </Card>;
}

function App() {
  const [form] = Form.useForm();
  const [data,setData] = useState(null);
  const [error,setError] = useState('');
  const [loading,setLoading] = useState(false);
  const active=useRef(null);
  useEffect(() => () => active.current?.abort(), []);
  const cancel = () => {
    active.current?.abort();
    active.current=null;
    setLoading(false);
    setData(null);
    setError('');
  };
  const submit = async values => {
    cancel();
    const request = new AbortController();
    active.current=request;
    setLoading(true);
    try {
      const result=await fetchReport(values.site, values.days, values.token, request.signal);
      if(active.current===request && !request.signal.aborted) setData(result);
    } catch(err) {
      if(active.current===request && !request.signal.aborted) setError(err instanceof Error ? err.message : '报表请求失败');
    } finally {
      if(active.current===request) { active.current=null;setLoading(false); }
    }
  };
  return <ConfigProvider theme={{token:{colorPrimary:'#176a83',borderRadius:10,fontFamily:'system-ui, -apple-system, "Segoe UI", sans-serif'}}}>
    <Layout className="shell">
      <Layout.Header className="header"><span className="brand-mark" aria-hidden="true">↗</span><strong>Backlink Manager</strong><span className="local">本地 · 只读</span></Layout.Header>
      <Layout.Content className="content">
        <div className="page-heading"><Typography.Title level={2}>外链监控</Typography.Title><Typography.Text type="secondary">查看候选外链状态与历史检测记录</Typography.Text></div>
        <Card className="filters">
          <Form form={form} layout="vertical" initialValues={{days:30}} onFinish={submit} onValuesChange={cancel} autoComplete="off">
            <Row gutter={[16,8]} align="bottom">
              <Col xs={24} sm={8} lg={5}><Form.Item name="site" label="站点 ID" rules={[{required:true,message:'请输入站点 ID'},{pattern:/^[1-9]\d{0,15}$/,message:'请输入有效的站点 ID'}]}><Input inputMode="numeric" placeholder="例如 1" /></Form.Item></Col>
              <Col xs={24} sm={8} lg={5}><Form.Item name="days" label="时间范围" rules={[{required:true}]}><Select options={[7,14,30,60,90].map(value=>({value,label:'最近 '+value+' 天'}))}/></Form.Item></Col>
              <Col xs={24} sm={8} lg={9}><Form.Item name="token" label="管理员令牌" rules={[{required:true,message:'请输入令牌'}]}><Input.Password autoComplete="off" placeholder="仅保留在本页内存" /></Form.Item></Col>
              <Col xs={24} lg={5}><Form.Item><Space wrap><Button type="primary" htmlType="submit" loading={loading}>查询报表</Button><Button onClick={()=>{form.resetFields();cancel();}}>清除</Button></Space></Form.Item></Col>
            </Row>
          </Form>
        </Card>
        {error && <Alert type="error" showIcon message={error}/>}
        {!data && !loading && !error && <Card><Empty description="输入站点 ID 和管理员令牌查询真实报表" /></Card>}
        {data && <>
          <div className="result-heading"><Typography.Title level={4}>{data.domain}</Typography.Title><Typography.Text type="secondary">数据时间 {data.as_of}</Typography.Text></div>
          <Row gutter={[12,12]}>{metrics.map(([key,title,color])=><Col xs={12} md={8} xl={4} key={key}><Card size="small"><Statistic title={title} value={data.latest[key]} valueStyle={{color,fontWeight:600}}/></Card></Col>)}</Row>
          <Trend rows={data.trend}/>
          <Card title="每日检测明细" extra={<span className="muted">重复检测均计数</span>}><Table rowKey="day" columns={columns} dataSource={[...data.trend].reverse()} size="middle" scroll={{x:650}} pagination={{pageSize:10,showSizeChanger:false}}/></Card>
          <Alert type="info" showIcon message="未检测到不代表外链已删除；历史趋势是观测次数，不是独立外链数。"/>
        </>}
      </Layout.Content>
    </Layout>
  </ConfigProvider>;
}

createRoot(document.getElementById('root')).render(<App />);

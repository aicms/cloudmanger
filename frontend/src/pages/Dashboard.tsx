import React, { useEffect, useState, useCallback, lazy, Suspense, useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import { Card, Col, Row, Space, Table, Tag, Skeleton, Empty, Button, theme } from 'antd'
import {
  CloudServerOutlined,
  GlobalOutlined,
  WarningOutlined,
  ReloadOutlined,
  ArrowRightOutlined,
  ExclamationCircleOutlined,
  ClockCircleOutlined,
  HistoryOutlined,
} from '@ant-design/icons'
import { dashboardApi } from '../api'
import type { DashboardOverview, ExpiryReminder, OperationLog } from '../types'
import { ACTION_LABELS, formatTime, providerName, regionName } from '../utils/format'
import PageHeader from '../components/PageHeader'
import { useAuthStore } from '../stores/auth'

const ProviderChart = lazy(() => import('./DashboardCharts').then((m) => ({ default: m.ProviderChart })))
const StatusChart = lazy(() => import('./DashboardCharts').then((m) => ({ default: m.StatusChart })))

const PALETTE = ['#FF6A00', '#1677ff', '#722ed1', '#52c41a', '#fa8c16', '#13c2c2']

type StatProps = {
  title: string
  value: number
  icon: React.ReactNode
  color: string
  sub?: React.ReactNode
  to?: string
}

// 统计卡片：传入 to 时可点击跳转对应业务页
function StatCard({ title, value, icon, color, sub, to }: StatProps) {
  const navigate = useNavigate()
  const { token } = theme.useToken()
  const clickable = !!to
  return (
    <Card
      className={clickable ? 'cm-card-hover cm-clickable' : undefined}
      styles={{ body: { padding: '18px 20px' } }}
      onClick={() => to && navigate(to)}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
        <div
          className="cm-stat-icon"
          style={{
            width: 46,
            height: 46,
            flex: '0 0 auto',
            borderRadius: 12,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            fontSize: 21,
            color,
            background: `${color}14`,
          }}
        >
          {icon}
        </div>
        <div style={{ flex: 1, minWidth: 0 }}>
          <div style={{ fontSize: 13, color: token.colorTextSecondary, lineHeight: '20px' }}>{title}</div>
          <div
            className="mono-num"
            style={{ fontSize: 26, fontWeight: 600, lineHeight: '34px', color: token.colorText }}
          >
            {value}
          </div>
          {sub && (
            <div
              title={typeof sub === 'string' ? sub : undefined}
              style={{
                fontSize: 12,
                color: token.colorTextTertiary,
                whiteSpace: 'nowrap',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
              }}
            >
              {sub}
            </div>
          )}
        </div>
        {clickable && <ArrowRightOutlined style={{ color: '#bfbfbf', fontSize: 13 }} />}
      </div>
    </Card>
  )
}

const statusMap: Record<string, string> = {
  Running: '运行中',
  Stopped: '已停止',
  Starting: '启动中',
  Stopping: '停止中',
}
const statusColor: Record<string, string> = {
  Running: '#52c41a',
  Stopped: '#ff4d4f',
  Starting: '#fa8c16',
  Stopping: '#fa8c16',
}

function ChartEmpty() {
  return (
    <div style={{ height: 240, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无服务器数据" />
    </div>
  )
}

export default function Dashboard() {
  const [data, setData] = useState<DashboardOverview | null>(null)
  const [refreshing, setRefreshing] = useState(false)
  const [updatedAt, setUpdatedAt] = useState('')
  const navigate = useNavigate()
  const { user } = useAuthStore()
  const userName = user?.display_name || user?.username || '管理员'
  const { token } = theme.useToken()

  const load = useCallback(async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    try {
      const d = await dashboardApi.overview()
      setData(d)
      setUpdatedAt(new Date().toLocaleTimeString('zh-CN', { hour12: false }))
    } finally {
      if (isRefresh) setRefreshing(false)
    }
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const hasProviderData = useMemo(
    () => Object.values(data?.provider_dist || {}).some((v) => v > 0),
    [data],
  )
  const hasStatusData = useMemo(
    () => Object.values(data?.status_dist || {}).some((v) => v > 0),
    [data],
  )
  const regionEntries = useMemo(
    () =>
      Object.entries(data?.region_dist || {})
        .filter(([, v]) => v > 0)
        .sort((a, b) => b[1] - a[1])
        .slice(0, 6),
    [data],
  )

  const providerChartOpt = useMemo(
    () => ({
      tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
      legend: {
        bottom: 0,
        icon: 'circle',
        itemWidth: 8,
        itemHeight: 8,
        textStyle: { color: token.colorTextSecondary },
      },
      series: [
        {
          type: 'pie',
          radius: ['45%', '72%'],
          center: ['50%', '44%'],
          avoidLabelOverlap: true,
          itemStyle: { borderColor: token.colorBgContainer, borderWidth: 2, borderRadius: 6 },
          label: { show: false },
          emphasis: { label: { show: true, fontSize: 14, fontWeight: 600, formatter: '{b}\n{c}' } },
          data: Object.entries(data?.provider_dist || {}).map(([k, v]) => ({
            name: providerName(k),
            value: v,
          })),
          color: PALETTE,
        },
      ],
    }),
    [data, token],
  )

  const statusChartOpt = useMemo(
    () => ({
      tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
      grid: { left: '3%', right: '4%', bottom: '3%', top: 16, containLabel: true },
      xAxis: {
        type: 'category',
        data: Object.keys(data?.status_dist || {}).map((k) => statusMap[k] || k),
        axisLabel: { color: token.colorTextSecondary },
        axisLine: { lineStyle: { color: token.colorBorderSecondary } },
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        splitLine: { lineStyle: { color: token.colorBorderSecondary } },
        axisLabel: { color: token.colorTextSecondary },
      },
      series: [
        {
          type: 'bar',
          data: Object.entries(data?.status_dist || {}).map(([k, v]) => ({
            value: v,
            itemStyle: { color: statusColor[k] || '#1677ff', borderRadius: [6, 6, 0, 0] },
          })),
          barWidth: '46%',
        },
      ],
    }),
    [data, token],
  )

  const logColumns = useMemo(
    () => [
      {
        title: '时间',
        dataIndex: 'created_at',
        width: 150,
        render: (v: string) => <span className="mono-num">{formatTime(v)}</span>,
      },
      { title: '用户', dataIndex: 'username', width: 90 },
      {
        title: '操作',
        dataIndex: 'action',
        width: 140,
        render: (v: string) => <Tag>{ACTION_LABELS[v] || v}</Tag>,
      },
      { title: '详情', dataIndex: 'detail', ellipsis: true },
      {
        title: '结果',
        dataIndex: 'status',
        width: 80,
        render: (v: string) => (v === 'success' ? <Tag color="green">成功</Tag> : <Tag color="red">失败</Tag>),
      },
    ],
    [],
  )

  const sectionTitle = (text: string) => (
    <div style={{ fontSize: 13, fontWeight: 500, color: token.colorTextSecondary, marginBottom: 8 }}>{text}</div>
  )

  return (
    <div>
      <PageHeader
        title="仪表盘"
        description={`${userName}，这是当前跨云资源的整体概览`}
        extra={
          <Space size={10}>
            {updatedAt && (
              <span style={{ fontSize: 12, color: token.colorTextTertiary }}>更新于 {updatedAt}</span>
            )}
            <Button icon={<ReloadOutlined />} onClick={() => load(true)} loading={refreshing}>
              刷新
            </Button>
          </Space>
        }
      />

      {/* 核心指标 */}
      {!data ? (
        <Row gutter={[16, 16]}>
          {Array.from({ length: 4 }).map((_, i) => (
            <Col xs={12} sm={12} md={6} key={i}>
              <Card styles={{ body: { padding: 20 } }}>
                <Skeleton active paragraph={{ rows: 1 }} title={{ width: '60%' }} />
              </Card>
            </Col>
          ))}
        </Row>
      ) : (
        <Row gutter={[16, 16]}>
          <Col xs={12} sm={12} md={6}>
            <StatCard
              title="云服务器总数"
              value={data.server_total}
              icon={<CloudServerOutlined />}
              color="#1677ff"
              to="/servers"
              sub={`运行中 ${data.server_running} · 已停止 ${data.server_stopped}`}
            />
          </Col>
          <Col xs={12} sm={12} md={6}>
            <StatCard
              title="域名总数"
              value={data.domain_total}
              icon={<GlobalOutlined />}
              color="#722ed1"
              to="/domains"
              sub={`30 天内到期 ${data.domain_expiring} · 已过期 ${data.domain_expired}`}
            />
          </Col>
          <Col xs={12} sm={12} md={6}>
            <StatCard
              title="已过期资源"
              value={data.server_expired + data.domain_expired}
              icon={<ExclamationCircleOutlined />}
              color="#ff4d4f"
              sub={`服务器 ${data.server_expired} · 域名 ${data.domain_expired}`}
            />
          </Col>
          <Col xs={12} sm={12} md={6}>
            <StatCard
              title="30 天内到期"
              value={data.server_expiring + data.domain_expiring}
              icon={<ClockCircleOutlined />}
              color="#fa8c16"
              sub={`服务器 ${data.server_expiring} · 域名 ${data.domain_expiring}`}
            />
          </Col>
        </Row>
      )}

      {/* 资源分布 + 到期提醒 */}
      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={16}>
          <Card title="资源分布" style={{ height: '100%' }}>
            <Row gutter={[16, 16]}>
              <Col xs={24} sm={8}>
                {sectionTitle('云厂商分布')}
                {!data ? (
                  <Skeleton active paragraph={{ rows: 6 }} />
                ) : !hasProviderData ? (
                  <ChartEmpty />
                ) : (
                  <Suspense fallback={<Skeleton active paragraph={{ rows: 6 }} />}>
                    <ProviderChart option={providerChartOpt} />
                  </Suspense>
                )}
              </Col>
              <Col xs={24} sm={8}>
                {sectionTitle('服务器状态')}
                {!data ? (
                  <Skeleton active paragraph={{ rows: 6 }} />
                ) : !hasStatusData ? (
                  <ChartEmpty />
                ) : (
                  <Suspense fallback={<Skeleton active paragraph={{ rows: 6 }} />}>
                    <StatusChart option={statusChartOpt} />
                  </Suspense>
                )}
              </Col>
              <Col xs={24} sm={8}>
                {sectionTitle('地域分布 Top 6')}
                {!data ? (
                  <Skeleton active paragraph={{ rows: 6 }} />
                ) : regionEntries.length === 0 ? (
                  <ChartEmpty />
                ) : (
                  <Space direction="vertical" size={12} style={{ width: '100%', paddingTop: 8 }}>
                    {regionEntries.map(([code, count]) => {
                      const max = regionEntries[0][1] || 1
                      return (
                        <div key={code}>
                          <div
                            style={{
                              display: 'flex',
                              justifyContent: 'space-between',
                              fontSize: 12,
                              marginBottom: 4,
                              color: token.colorTextSecondary,
                            }}
                          >
                            <span
                              title={regionName(code)}
                              style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                            >
                              {regionName(code).split(' (')[0]}
                            </span>
                            <span className="mono-num" style={{ color: token.colorText, flex: '0 0 auto', marginLeft: 8 }}>
                              {count} 台
                            </span>
                          </div>
                          <div
                            style={{
                              height: 6,
                              borderRadius: 3,
                              background: token.colorFillTertiary,
                              overflow: 'hidden',
                            }}
                          >
                            <div
                              style={{
                                width: `${(count / max) * 100}%`,
                                height: '100%',
                                borderRadius: 3,
                                background: '#1677ff',
                                transition: 'width 0.3s ease',
                              }}
                            />
                          </div>
                        </div>
                      )
                    })}
                  </Space>
                )}
              </Col>
            </Row>
          </Card>
        </Col>
        <Col xs={24} lg={8}>
          <Card
            style={{ height: '100%' }}
            styles={{ body: { padding: 12, maxHeight: 340, overflow: 'auto' } }}
            title={
              <span>
                <WarningOutlined style={{ color: '#faad14', marginRight: 8 }} />
                到期提醒
              </span>
            }
            extra={
              data ? (
                <Space size={4}>
                  <Tag color="red" style={{ marginInlineEnd: 0 }}>
                    已过期 {data.domain_expired + data.server_expired}
                  </Tag>
                  <Tag color="orange" style={{ marginInlineEnd: 0 }}>
                    30 天内 {data.domain_expiring + data.server_expiring}
                  </Tag>
                </Space>
              ) : null
            }
          >
            {!data ? (
              <Skeleton active paragraph={{ rows: 4 }} />
            ) : (
              <Table
                size="small"
                rowKey={(r: ExpiryReminder) => `${r.kind}-${r.id}`}
                dataSource={data.expiry_reminders}
                pagination={false}
                scroll={{ x: 350 }}
                onRow={(r: ExpiryReminder) => ({
                  onClick: () =>
                    navigate(
                      r.kind === 'domain'
                        ? r.days_left < 0
                          ? '/domains?status=expired'
                          : '/domains?status=expiring'
                        : r.days_left < 0
                          ? '/servers?expiry=expired'
                          : '/servers?expiry=expiring',
                    ),
                  style: { cursor: 'pointer' },
                })}
                locale={{ emptyText: <Empty description="暂无到期或即将到期资源" /> }}
                columns={[
                  {
                    title: '资源',
                    dataIndex: 'name',
                    ellipsis: true,
                    render: (v: string) => <strong style={{ color: token.colorLink }}>{v}</strong>,
                  },
                  {
                    title: '类型',
                    dataIndex: 'kind',
                    width: 64,
                    render: (v: string) => (
                      <Tag color={v === 'domain' ? 'purple' : 'blue'} style={{ marginInlineEnd: 0 }}>
                        {v === 'domain' ? '域名' : '服务器'}
                      </Tag>
                    ),
                  },
                  {
                    title: '到期日',
                    dataIndex: 'expiry_date',
                    width: 100,
                    render: (v: string) => (
                      <span className="mono-num" style={{ whiteSpace: 'nowrap' }}>
                        {v.slice(0, 10)}
                      </span>
                    ),
                  },
                  {
                    title: '剩余',
                    dataIndex: 'days_left',
                    width: 100,
                    render: (d: number) => (
                      <Tag color={d < 0 ? 'red' : d <= 7 ? 'volcano' : 'orange'} style={{ marginInlineEnd: 0 }}>
                        {d < 0 ? `已过期 ${-d} 天` : d === 0 ? '今日到期' : `${d} 天`}
                      </Tag>
                    ),
                  },
                ]}
              />
            )}
          </Card>
        </Col>
      </Row>

      {/* 最近操作 */}
      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col span={24}>
          <Card
            title={
              <span>
                <HistoryOutlined style={{ color: '#1677ff', marginRight: 8 }} />
                最近操作
              </span>
            }
            extra={
              <Button type="link" size="small" onClick={() => navigate('/logs')}>
                查看全部 <ArrowRightOutlined />
              </Button>
            }
            styles={{ body: { padding: 12 } }}
          >
            {!data ? (
              <Skeleton active paragraph={{ rows: 4 }} />
            ) : (
              <Table<OperationLog>
                size="small"
                rowKey="id"
                dataSource={data.recent_logs || []}
                pagination={false}
                scroll={{ x: 720 }}
                onRow={() => ({ onClick: () => navigate('/logs'), style: { cursor: 'pointer' } })}
                locale={{ emptyText: <Empty description="暂无操作日志" image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
                columns={logColumns}
              />
            )}
          </Card>
        </Col>
      </Row>
    </div>
  )
}

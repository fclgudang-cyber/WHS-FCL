import type { App } from 'vue';

import {
  Alert,
  Button,
  Card,
  Checkbox,
  Col,
  DatePicker,
  Descriptions,
  Divider,
  Dropdown,
  Form,
  Input,
  InputNumber,
  Layout,
  Menu,
  Modal,
  Popconfirm,
  Row,
  Select,
  Space,
  Spin,
  Switch,
  Table,
  Tabs,
  Tag,
  Tree,
} from 'ant-design-vue';

/**
 * Register global components
 * @param app
 */
export function registerGlobComp(app: App) {
  app
    .use(Input)
    .use(Button)
    .use(Layout)
    .use(Space)
    .use(Alert)
    .use(InputNumber)
    .use(Card)
    .use(Descriptions)
    .use(Col)
    .use(Row)
    .use(Form)
    .use(Switch)
    .use(Table)
    .use(Spin)
    .use(Select)
    .use(Popconfirm)
    .use(Modal)
    .use(Dropdown)
    .use(Tag)
    .use(Tabs)
    .use(Divider)
    .use(Menu)
    .use(Tree)
    .use(Checkbox)
    .use(DatePicker);
}
